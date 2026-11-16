package pemeriksaan

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"erm-dokter/internal/middleware"
	"erm-dokter/internal/pkg/crypto"
	"erm-dokter/internal/pkg/response"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/shared/apperror"
)

type Handler struct {
	pemeriksaanService Service
	encryptionKey      string
}

func NewHandler(service Service, encryptionKey string) *Handler {
	return &Handler{
		pemeriksaanService: service,
		encryptionKey:      encryptionKey,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux, authMiddleware func(http.HandlerFunc) http.HandlerFunc, timeoutMiddleware func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /api/v1/pemeriksaan/kesadaran", authMiddleware(timeoutMiddleware(h.DaftarKesadaran)))
	mux.HandleFunc("GET /api/v1/pemeriksaan/{status_lanjut}/pasien/{id_pasien}", authMiddleware(timeoutMiddleware(h.DaftarPemeriksaanByRM)))
	mux.HandleFunc("GET /api/v1/pemeriksaan/{status_lanjut}/{id_kunjungan}", authMiddleware(timeoutMiddleware(h.DaftarPemeriksaan)))
	mux.HandleFunc("GET /api/v1/pemeriksaan/{status_lanjut}/{id_kunjungan}/{id_pemeriksaan}", authMiddleware(timeoutMiddleware(h.DetailPemeriksaan)))
	mux.HandleFunc("POST /api/v1/pemeriksaan/{status_lanjut}/{id_kunjungan}", authMiddleware(timeoutMiddleware(h.SimpanPemeriksaan)))
	mux.HandleFunc("PUT /api/v1/pemeriksaan/{status_lanjut}/{id_kunjungan}/{id_pemeriksaan}", authMiddleware(timeoutMiddleware(h.UpdatePemeriksaan)))
	mux.HandleFunc("DELETE /api/v1/pemeriksaan/{status_lanjut}/{id_kunjungan}/{id_pemeriksaan}", authMiddleware(timeoutMiddleware(h.HapusPemeriksaan)))
}

func (h *Handler) DaftarPemeriksaan(w http.ResponseWriter, r *http.Request) {
	idKunjungan := r.PathValue("id_kunjungan")
	statusLanjut := r.PathValue("status_lanjut")

	status, ok := shared.ParseStatusLanjutWithSemua(statusLanjut)
	if !ok {
		apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
		return
	}

	noRawat, err := crypto.Decrypt(idKunjungan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID kunjungan tidak valid"))
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	filter := FilterDaftarPemeriksaan{
		Tanggal: q.Get("tanggal"),
		Page:    page,
		Limit:   limit,
	}

	filter.Sanitize()
	if errs := filter.Validate(); errs != nil {
		apperror.HandleError(w, errs)
		return
	}

	daftarPemeriksaan, meta, err := h.pemeriksaanService.DaftarPemeriksaan(r.Context(), noRawat, status, filter)
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	for i := range daftarPemeriksaan {
		pemeriksaan := &daftarPemeriksaan[i]
		if encrypted, err := crypto.Encrypt(pemeriksaan.CompositeKey(), h.encryptionKey); err == nil {
			pemeriksaan.Id = encrypted
		}
		pemeriksaan.IdKunjungan = idKunjungan
	}

	response.SuccessWithMeta(w, "Berhasil mengambil daftar pemeriksaan", daftarPemeriksaan, meta)
}

func (h *Handler) DaftarPemeriksaanByRM(w http.ResponseWriter, r *http.Request) {
	idPasien := r.PathValue("id_pasien")
	statusLanjut := r.PathValue("status_lanjut")

	status, ok := shared.ParseStatusLanjutWithSemua(statusLanjut)
	if !ok {
		apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
		return
	}

	noRekamMedis, err := crypto.Decrypt(idPasien, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pasien tidak valid"))
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	filter := FilterDaftarPemeriksaan{
		Tanggal: q.Get("tanggal"),
		Page:    page,
		Limit:   limit,
	}

	filter.Sanitize()
	if errs := filter.Validate(); errs != nil {
		apperror.HandleError(w, errs)
		return
	}

	daftarPemeriksaan, meta, err := h.pemeriksaanService.DaftarPemeriksaanByRM(r.Context(), noRekamMedis, status, filter)
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	for i := range daftarPemeriksaan {
		pemeriksaan := &daftarPemeriksaan[i]
		if encrypted, err := crypto.Encrypt(pemeriksaan.CompositeKey(), h.encryptionKey); err == nil {
			pemeriksaan.Id = encrypted
		}
		if encryptedIdKunjungan, err := crypto.Encrypt(pemeriksaan.NoRawat, h.encryptionKey); err == nil {
			pemeriksaan.IdKunjungan = encryptedIdKunjungan
		}
	}

	response.SuccessWithMeta(w, "Berhasil mengambil riwayat pemeriksaan pasien", daftarPemeriksaan, meta)
}

func (h *Handler) DetailPemeriksaan(w http.ResponseWriter, r *http.Request) {
	idKunjungan := r.PathValue("id_kunjungan")
	statusLanjut := r.PathValue("status_lanjut")
	encryptedIdPemeriksaan := r.PathValue("id_pemeriksaan")

	status, ok := shared.ParseStatusLanjut(statusLanjut)
	if !ok {
		apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
		return
	}

	noRawat, err := crypto.Decrypt(idKunjungan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID kunjungan tidak valid"))
		return
	}

	decryptedIdPemeriksaan, err := crypto.Decrypt(encryptedIdPemeriksaan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak valid"))
		return
	}

	idPemeriksaan, err := ParseIdPemeriksaan(decryptedIdPemeriksaan)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak valid"))
		return
	}

	if idPemeriksaan.NoRawat != noRawat {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak sesuai dengan ID kunjungan"))
		return
	}

	pemeriksaan, err := h.pemeriksaanService.DetailPemeriksaan(r.Context(), idPemeriksaan, status)
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	pemeriksaan.Id = encryptedIdPemeriksaan
	pemeriksaan.IdKunjungan = idKunjungan

	response.Success(w, "Berhasil mengambil detail pemeriksaan", pemeriksaan)
}

func (h *Handler) DaftarKesadaran(w http.ResponseWriter, r *http.Request) {
	rawStatus := strings.TrimSpace(r.URL.Query().Get("status_lanjut"))
	if rawStatus != "" {
		status, ok := shared.ParseStatusLanjut(rawStatus)
		if !ok {
			apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
			return
		}
		daftarKesadaran := h.pemeriksaanService.DaftarKesadaranByStatus(r.Context(), status)
		response.Success(w, "Berhasil mengambil referensi tingkat kesadaran", daftarKesadaran)
		return
	}

	daftarKesadaran := h.pemeriksaanService.DaftarKesadaran(r.Context())
	response.Success(w, "Berhasil mengambil referensi tingkat kesadaran", daftarKesadaran)
}

func (h *Handler) SimpanPemeriksaan(w http.ResponseWriter, r *http.Request) {
	idKunjungan := r.PathValue("id_kunjungan")
	statusLanjut := r.PathValue("status_lanjut")

	status, ok := shared.ParseStatusLanjut(statusLanjut)
	if !ok {
		apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
		return
	}

	noRawatURL, err := crypto.Decrypt(idKunjungan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID kunjungan tidak valid"))
		return
	}

	var req SimpanPemeriksaanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("Format data pemeriksaan tidak valid"))
		return
	}

	if req.NoRawat != noRawatURL {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak sesuai dengan ID kunjungan"))
		return
	}

	req.Sanitize()
	if errs := req.ValidateForStatus(status); errs != nil {
		apperror.HandleError(w, errs)
		return
	}

	kodeDokter, err := middleware.GetKodeDokter(r.Context())
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	pemeriksaan, err := h.pemeriksaanService.SimpanPemeriksaan(r.Context(), kodeDokter, status, req)
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	if pemeriksaan != nil {
		if encrypted, err := crypto.Encrypt(pemeriksaan.CompositeKey(), h.encryptionKey); err == nil {
			pemeriksaan.Id = encrypted
		}
		pemeriksaan.IdKunjungan = idKunjungan
	}

	response.Created(w, "Berhasil menyimpan data pemeriksaan", pemeriksaan)
}

func (h *Handler) UpdatePemeriksaan(w http.ResponseWriter, r *http.Request) {
	idKunjungan := r.PathValue("id_kunjungan")
	statusLanjut := r.PathValue("status_lanjut")
	encryptedIdPemeriksaan := r.PathValue("id_pemeriksaan")

	status, ok := shared.ParseStatusLanjut(statusLanjut)
	if !ok {
		apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
		return
	}

	noRawat, err := crypto.Decrypt(idKunjungan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID kunjungan tidak valid"))
		return
	}

	decryptedIdPemeriksaan, err := crypto.Decrypt(encryptedIdPemeriksaan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak valid"))
		return
	}

	idPemeriksaan, err := ParseIdPemeriksaan(decryptedIdPemeriksaan)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak valid"))
		return
	}

	if idPemeriksaan.NoRawat != noRawat {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak sesuai dengan ID kunjungan"))
		return
	}

	var req UpdatePemeriksaanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("Format data pemeriksaan tidak valid"))
		return
	}

	req.Sanitize()
	if errs := req.ValidateForStatus(status); errs != nil {
		apperror.HandleError(w, errs)
		return
	}

	kodeDokter, err := middleware.GetKodeDokter(r.Context())
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	pemeriksaan, err := h.pemeriksaanService.UpdatePemeriksaan(r.Context(), kodeDokter, idPemeriksaan, status, req)
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	if pemeriksaan != nil {
		if encrypted, err := crypto.Encrypt(pemeriksaan.CompositeKey(), h.encryptionKey); err == nil {
			pemeriksaan.Id = encrypted
		}
		pemeriksaan.IdKunjungan = idKunjungan
	}

	response.Success(w, "Berhasil memperbarui data pemeriksaan", pemeriksaan)
}

func (h *Handler) HapusPemeriksaan(w http.ResponseWriter, r *http.Request) {
	idKunjungan := r.PathValue("id_kunjungan")
	statusLanjut := r.PathValue("status_lanjut")
	encryptedIdPemeriksaan := r.PathValue("id_pemeriksaan")

	status, ok := shared.ParseStatusLanjut(statusLanjut)
	if !ok {
		apperror.HandleError(w, apperror.NewBusinessError("Status lanjut tidak valid"))
		return
	}

	noRawat, err := crypto.Decrypt(idKunjungan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID kunjungan tidak valid"))
		return
	}

	decryptedIdPemeriksaan, err := crypto.Decrypt(encryptedIdPemeriksaan, h.encryptionKey)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak valid"))
		return
	}

	idPemeriksaan, err := ParseIdPemeriksaan(decryptedIdPemeriksaan)
	if err != nil {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak valid"))
		return
	}

	if idPemeriksaan.NoRawat != noRawat {
		apperror.HandleError(w, apperror.NewBusinessError("ID pemeriksaan tidak sesuai dengan ID kunjungan"))
		return
	}

	kodeDokter, err := middleware.GetKodeDokter(r.Context())
	if err != nil {
		apperror.HandleError(w, err)
		return
	}

	if err := h.pemeriksaanService.HapusPemeriksaan(r.Context(), kodeDokter, idPemeriksaan, status); err != nil {
		apperror.HandleError(w, err)
		return
	}

	response.Success(w, "Berhasil menghapus data pemeriksaan", nil)
}
