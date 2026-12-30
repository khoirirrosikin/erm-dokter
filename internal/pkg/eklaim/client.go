package eklaim

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxResponseBodyBytes = 2 << 20

type UpstreamError struct {
	Method  string
	Message string
}

func (e *UpstreamError) Error() string {
	if e.Method != "" {
		return fmt.Sprintf("E-Klaim menolak %s: %s", e.Method, e.Message)
	}
	return fmt.Sprintf("E-Klaim menolak permintaan: %s", e.Message)
}

type Client interface {
	SimulasiGrouper(ctx context.Context, param ParameterSimulasi) (*HasilSimulasi, error)
}

type ParameterSimulasi struct {
	NomorSEP      string
	NomorKartu    string
	NomorRM       string
	NamaPasien    string
	TanggalLahir  string
	Gender        string
	JenisRawat    string
	KelasRawat    string
	TanggalMasuk  string
	TanggalPulang string
	CaraPulang    string
	Diagnosa      []string
	Prosedur      []string
	NamaDokter    string
	CoderNIK      string
}

type SpecialCMGDetail struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Tariff      int64  `json:"tariff"`
	Type        string `json:"type"`
}

type HasilSimulasi struct {
	KodeCBG       string             `json:"kode_cbg"`
	DeskripsiCBG  string             `json:"deskripsi_cbg"`
	Tarif         int64              `json:"tarif"`
	BaseTarif     int64              `json:"base_tarif"`
	Kelas         string             `json:"kelas"`
	JenisRawat    string             `json:"jenis_rawat"`
	SeverityLevel string             `json:"severity_level"`
	SpecialCMG    []SpecialCMGDetail `json:"special_cmg,omitempty"`
}

type client struct {
	baseURL         string
	encryptionKey   string
	kodeRS          string
	kodeTarif       string
	defaultCoderNIK string
	httpClient      *http.Client
}

func NewClient(
	baseURL string,
	encryptionKey string,
	kodeRS string,
	kodeTarif string,
	defaultCoderNIK string,
	timeout time.Duration,
) Client {
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	if kodeTarif == "" {
		kodeTarif = "CP"
	}
	if defaultCoderNIK == "" {
		defaultCoderNIK = "1234567890123456"
	}

	return &client{
		baseURL:         strings.TrimSpace(baseURL),
		encryptionKey:   strings.TrimSpace(encryptionKey),
		kodeRS:          strings.TrimSpace(kodeRS),
		kodeTarif:       strings.TrimSpace(kodeTarif),
		defaultCoderNIK: strings.TrimSpace(defaultCoderNIK),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *client) SimulasiGrouper(ctx context.Context, param ParameterSimulasi) (*HasilSimulasi, error) {
	if c.baseURL == "" || c.encryptionKey == "" {
		return nil, errors.New("konfigurasi E-Klaim belum disetel (EKLAIM_BASE_URL atau EKLAIM_ENCRYPTION_KEY kosong)")
	}

	if strings.TrimSpace(param.NomorSEP) == "" {
		return nil, errors.New("nomor SEP simulasi wajib diisi")
	}

	coderNIK := strings.TrimSpace(param.CoderNIK)
	if coderNIK == "" {
		coderNIK = c.defaultCoderNIK
	}

	nomorKartu := strings.TrimSpace(param.NomorKartu)
	if nomorKartu == "" {
		nomorKartu = "0000000000000"
	}

	newClaimReq := map[string]any{
		"metadata": map[string]string{
			"method": "new_claim",
		},
		"data": map[string]string{
			"nomor_kartu": nomorKartu,
			"nomor_sep":   param.NomorSEP,
			"nomor_rm":    param.NomorRM,
			"nama_pasien": param.NamaPasien,
			"tgl_lahir":   param.TanggalLahir,
			"gender":      param.Gender,
		},
	}

	newClaimResp, err := c.sendRequest(ctx, newClaimReq)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat klaim simulasi E-Klaim: %w", err)
	}
	if !isWSResponseOK(newClaimResp) {
		return nil, &UpstreamError{
			Method:  "new_claim",
			Message: strings.TrimSpace(newClaimResp.Metadata.Message),
		}
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		deleteReq := map[string]any{
			"metadata": map[string]string{
				"method": "delete_claim",
			},
			"data": map[string]string{
				"nomor_sep": param.NomorSEP,
				"coder_nik": coderNIK,
			},
		}
		_, _ = c.sendRequest(cleanupCtx, deleteReq)
	}()

	dischargeStatus := parseDischargeStatus(param.CaraPulang)

	jenisRawat := param.JenisRawat
	if jenisRawat == "" {
		jenisRawat = "2"
	}

	kelasRawat := param.KelasRawat
	if kelasRawat == "" {
		kelasRawat = "3"
	}

	tglMasuk := param.TanggalMasuk
	if len(tglMasuk) == 10 {
		tglMasuk += " 00:00:00"
	}
	tglPulang := param.TanggalPulang
	if len(tglPulang) == 10 {
		tglPulang += " 23:59:59"
	}

	setClaimReq := map[string]any{
		"metadata": map[string]string{
			"method":    "set_claim_data",
			"nomor_sep": param.NomorSEP,
		},
		"data": map[string]any{
			"nomor_sep":         param.NomorSEP,
			"nomor_kartu":       nomorKartu,
			"tgl_masuk":         tglMasuk,
			"tgl_pulang":        tglPulang,
			"cara_masuk":        "gp",
			"jenis_rawat":       jenisRawat,
			"kelas_rawat":       kelasRawat,
			"adl_sub_acute":     0,
			"adl_chronic":       0,
			"icu_indikator":     0,
			"icu_los":           0,
			"upgrade_class_ind": 0,
			"add_payment_pct":   0,
			"birth_weight":      0,
			"discharge_status":  dischargeStatus,
			"tarif_rs": map[string]any{
				"prosedur_non_bedah": 0,
				"prosedur_bedah":     0,
				"konsultasi":         0,
				"tenaga_ahli":        0,
				"keperawatan":        0,
				"penunjang":          0,
				"radiologi":          0,
				"laboratorium":       0,
				"pelayanan_darah":    0,
				"rehabilitasi":       0,
				"kamar":              0,
				"rawat_intensif":     0,
				"obat":               0,
				"obat_kronis":        0,
				"obat_kemoterapi":    0,
				"alkes":              0,
				"bmhp":               0,
				"sewa_alat":          0,
			},
			"pemulasaraan_jenazah": 0,
			"kantong_darah":        0,
			"tarif_poli_eks":       0,
			"nama_dokter":          param.NamaDokter,
			"kode_tarif":           c.kodeTarif,
			"payor_id":             3,
			"payor_cd":             "JKN",
			"cob_cd":               0,
			"coder_nik":            coderNIK,
		},
	}

	setClaimResp, err := c.sendRequest(ctx, setClaimReq)
	if err != nil {
		return nil, fmt.Errorf("gagal set data klaim E-Klaim: %w", err)
	}

	if !isWSResponseOK(setClaimResp) {
		return nil, &UpstreamError{
			Method:  "set_claim_data",
			Message: strings.TrimSpace(setClaimResp.Metadata.Message),
		}
	}

	diagnosaStr := strings.Join(param.Diagnosa, "#")
	diagnosaSetReq := map[string]any{
		"metadata": map[string]string{
			"method":    "idrg_diagnosa_set",
			"nomor_sep": param.NomorSEP,
		},
		"data": map[string]string{
			"diagnosa": diagnosaStr,
		},
	}

	diagnosaResp, err := c.sendRequest(ctx, diagnosaSetReq)
	if err != nil {
		return nil, fmt.Errorf("gagal set diagnosa INACBG E-Klaim: %w", err)
	}

	if !isWSResponseOK(diagnosaResp) {
		return nil, &UpstreamError{
			Method:  "idrg_diagnosa_set",
			Message: strings.TrimSpace(diagnosaResp.Metadata.Message),
		}
	}

	if len(param.Prosedur) > 0 {
		prosedurStr := strings.Join(param.Prosedur, "#")
		procedureSetReq := map[string]any{
			"metadata": map[string]string{
				"method":    "idrg_procedure_set",
				"nomor_sep": param.NomorSEP,
			},
			"data": map[string]string{
				"procedure": prosedurStr,
			},
		}

		procedureResp, err := c.sendRequest(ctx, procedureSetReq)
		if err != nil {
			return nil, fmt.Errorf("gagal set prosedur INACBG E-Klaim: %w", err)
		}

		if !isWSResponseOK(procedureResp) {
			return nil, &UpstreamError{
				Method:  "idrg_procedure_set",
				Message: strings.TrimSpace(procedureResp.Metadata.Message),
			}
		}
	}

	grouperReq := map[string]any{
		"metadata": map[string]string{
			"method":  "grouper",
			"stage":   "1",
			"grouper": "idrg",
		},
		"data": map[string]string{
			"nomor_sep": param.NomorSEP,
		},
	}

	grouperResp, err := c.sendRequest(ctx, grouperReq)
	if err != nil {
		return nil, fmt.Errorf("gagal mengeksekusi grouper E-Klaim: %w", err)
	}

	if !isWSResponseOK(grouperResp) {
		return nil, &UpstreamError{
			Method:  "grouper",
			Message: strings.TrimSpace(grouperResp.Metadata.Message),
		}
	}

	return c.parseGrouperResult(grouperResp, jenisRawat)
}

func isWSResponseOK(resp *wsResponse) bool {
	if resp == nil {
		return false
	}
	switch code := resp.Metadata.Code.(type) {
	case nil:
		// Lanjut ke fallback cek message hanya jika metadata.code tidak disetel.
	case int:
		return code == 200
	case int32:
		return code == 200
	case int64:
		return code == 200
	case float64:
		return code == 200
	case float32:
		return code == 200
	case json.Number:
		trimmed := strings.TrimSpace(code.String())
		if trimmed != "" {
			return trimmed == "200"
		}
	case string:
		trimmed := strings.TrimSpace(code)
		if trimmed != "" {
			return trimmed == "200"
		}
	default:
		return false
	}
	return strings.EqualFold(strings.TrimSpace(resp.Metadata.Message), "ok")
}

type wsResponse struct {
	Metadata struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	} `json:"metadata"`
	Response struct {
		CBG struct {
			Code        string `json:"code"`
			Description string `json:"description"`
			Tariff      any    `json:"tariff"`
			BaseTariff  any    `json:"base_tariff"`
		} `json:"cbg"`
		SubAcute struct {
			Code        string `json:"code"`
			Description string `json:"description"`
			Tariff      any    `json:"tariff"`
		} `json:"sub_acute"`
		Chronic struct {
			Code        string `json:"code"`
			Description string `json:"description"`
			Tariff      any    `json:"tariff"`
		} `json:"chronic"`
		SpecialCMG []struct {
			Code        string `json:"code"`
			Description string `json:"description"`
			Tariff      any    `json:"tariff"`
			Type        string `json:"type"`
		} `json:"special_cmg"`
		Kelas string `json:"kelas"`
	} `json:"response"`
	ResponseINACBG struct {
		CBG struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"cbg"`
		BaseTariff any    `json:"base_tariff"`
		Tariff     any    `json:"tariff"`
		Kelas      string `json:"kelas"`
		SpecialCMG []struct {
			Code        string `json:"code"`
			Description string `json:"description"`
			Tariff      any    `json:"tariff"`
			Type        string `json:"type"`
		} `json:"special_cmg"`
	} `json:"response_inacbg"`
	ResponseIDRG struct {
		DRGCode        string `json:"drg_code"`
		DRGDescription string `json:"drg_description"`
		MDCNumber      string `json:"mdc_number"`
		MDCDescription string `json:"mdc_description"`
		CostWeight     string `json:"cost_weight"`
		TotalTarif     string `json:"total_tarif"`
		StatusCd       string `json:"status_cd"`
		ScriptVersion  string `json:"script_version"`
		LogicVersion   string `json:"logic_version"`
	} `json:"response_idrg"`
}

func (c *client) sendRequest(ctx context.Context, payload any) (*wsResponse, error) {
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal marshal request payload: %w", err)
	}

	encryptedPayload, err := Encrypt(jsonBytes, c.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("gagal enkripsi payload E-Klaim: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewBufferString(encryptedPayload))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("koneksi ke server E-Klaim gagal / timeout: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca respons server E-Klaim: %w", err)
	}
	if int64(len(respBody)) > maxResponseBodyBytes {
		return nil, fmt.Errorf("ukuran respons server E-Klaim melebihi batas %d bytes", maxResponseBodyBytes)
	}

	if len(respBody) == 0 {
		return nil, errors.New("respons dari server E-Klaim kosong")
	}

	decrypted, err := Decrypt(string(respBody), c.encryptionKey)
	if err != nil {
		var rawErr wsResponse
		if jsonErr := json.Unmarshal(respBody, &rawErr); jsonErr == nil &&
			strings.TrimSpace(rawErr.Metadata.Message) != "" &&
			!isWSResponseOK(&rawErr) {
			return &rawErr, nil
		}
		preview := strings.TrimSpace(string(respBody))
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}
		return nil, fmt.Errorf("gagal mendekripsi respons E-Klaim: %w (body: %s)", err, preview)
	}

	var parsed wsResponse
	if err := json.Unmarshal(decrypted, &parsed); err != nil {
		return nil, fmt.Errorf("gagal unmarshal JSON respons E-Klaim: %w", err)
	}

	return &parsed, nil
}

func (c *client) parseGrouperResult(resp *wsResponse, jenisRawat string) (*HasilSimulasi, error) {
	cbgCode := resp.ResponseINACBG.CBG.Code
	cbgDesc := resp.ResponseINACBG.CBG.Description
	tarif := parseTariffValue(resp.ResponseINACBG.Tariff)
	baseTarif := parseTariffValue(resp.ResponseINACBG.BaseTariff)
	kelas := resp.ResponseINACBG.Kelas
	specialCMGSource := resp.ResponseINACBG.SpecialCMG

	if cbgCode == "" && resp.ResponseIDRG.DRGCode != "" {
		cbgCode = resp.ResponseIDRG.DRGCode
		cbgDesc = resp.ResponseIDRG.DRGDescription
		tarif = parseTariffValue(resp.ResponseIDRG.TotalTarif)
		baseTarif = tarif
	}

	if cbgCode == "" && resp.Response.CBG.Code != "" {
		cbgCode = resp.Response.CBG.Code
		cbgDesc = resp.Response.CBG.Description
		tarif = parseTariffValue(resp.Response.CBG.Tariff)
		baseTarif = parseTariffValue(resp.Response.CBG.BaseTariff)
		kelas = resp.Response.Kelas
		specialCMGSource = resp.Response.SpecialCMG
	}

	if cbgCode == "" {
		return nil, &UpstreamError{
			Method:  "grouper",
			Message: "Hasil grouper E-Klaim tidak menghasilkan kode CBG/DRG",
		}
	}

	if baseTarif == 0 {
		baseTarif = tarif
	}

	severityLevel := "-"
	parts := strings.Split(cbgCode, "-")
	if len(parts) >= 4 {
		severityLevel = parts[3]
	}

	namaJenisRawat := "Rawat Jalan"
	if jenisRawat == "1" {
		namaJenisRawat = "Rawat Inap"
	}

	if kelas == "" {
		if jenisRawat == "1" {
			kelas = "Rawat Inap"
		} else {
			kelas = "Rawat Jalan"
		}
	}

	var specialCMGs []SpecialCMGDetail
	for _, sc := range specialCMGSource {
		specialCMGs = append(specialCMGs, SpecialCMGDetail{
			Code:        sc.Code,
			Description: sc.Description,
			Tariff:      parseTariffValue(sc.Tariff),
			Type:        sc.Type,
		})
	}

	return &HasilSimulasi{
		KodeCBG:       cbgCode,
		DeskripsiCBG:  cbgDesc,
		Tarif:         tarif,
		BaseTarif:     baseTarif,
		Kelas:         kelas,
		JenisRawat:    namaJenisRawat,
		SeverityLevel: severityLevel,
		SpecialCMG:    specialCMGs,
	}, nil
}

func parseDischargeStatus(caraPulang string) int {
	trimmed := strings.TrimSpace(caraPulang)
	if trimmed == "" {
		return 1
	}
	if code, err := strconv.Atoi(trimmed); err == nil && code >= 1 && code <= 5 {
		return code
	}
	return 1
}

func parseTariffValue(val any) int64 {
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case float64:
		return int64(math.Round(v))
	case float32:
		return int64(math.Round(float64(v)))
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case json.Number:
		return parseTariffString(v.String())
	case string:
		return parseTariffString(v)
	}
	return 0
}

func parseTariffString(s string) int64 {
	clean := strings.TrimSpace(s)
	if clean == "" {
		return 0
	}

	lastDot := strings.LastIndex(clean, ".")
	lastComma := strings.LastIndex(clean, ",")

	switch {
	case lastDot != -1 && lastComma != -1:
		if lastComma > lastDot {
			clean = strings.ReplaceAll(clean, ".", "")
			clean = strings.ReplaceAll(clean, ",", ".")
		} else {
			clean = strings.ReplaceAll(clean, ",", "")
		}
	case lastComma != -1:
		if strings.Count(clean, ",") == 1 && len(clean)-lastComma-1 <= 2 {
			clean = strings.ReplaceAll(clean, ",", ".")
		} else {
			clean = strings.ReplaceAll(clean, ",", "")
		}
	case lastDot != -1:
		if strings.Count(clean, ".") > 1 || len(clean)-lastDot-1 > 2 {
			clean = strings.ReplaceAll(clean, ".", "")
		}
	}

	if strings.Contains(clean, ".") {
		if f, err := strconv.ParseFloat(clean, 64); err == nil {
			return int64(math.Round(f))
		}
		return 0
	}

	if parsed, err := strconv.ParseInt(clean, 10, 64); err == nil {
		return parsed
	}
	return 0
}
