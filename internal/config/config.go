package config

import (
	"fmt"
	"log"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                      string
	AppPort                     string
	AppName                     string
	DBHost                      string
	DBPort                      string
	DBUser                      string
	DBPass                      string
	DBName                      string
	JWTSecret                   string
	UserKey                     string
	PasswordKey                 string
	EncryptionKey               string
	CORSOrigin                  string
	MaxEditRekamMedisJam        int
	MaxEditRekamMedisRalanJam   int
	MaxEditRekamMedisRanapJam   int
	KodePenjaminKunciBayar      []string
	KodeDepoFarmasi             []string
	URLBerkasDigital            string
	ServiceAPIKey               string
	KodeBerkasLabPK             []string
	KodeBerkasLabPA             []string
	KodeBerkasLabMB             []string
	LogFormat                   string
	LogLevel                    string
	LogFilePath                 string
	LoginRateLimitEnabled       bool
	LoginRateLimitRate          int
	LoginRateLimitWindowMinutes int
	EKLAIMBaseURL               string
	EKLAIMEncryptionKey         string
	EKLAIMKodeRS                string
	EKLAIMKodeTarif             string
	EKLAIMDefaultCoderNIK       string
	URLAntreanPoli              string
	AllowedIPs                  []string
	TrustedProxies              []string
}

func (c *Config) IsProduction() bool {
	return strings.ToLower(strings.TrimSpace(c.AppEnv)) == "production"
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("[INFO]\tFile .env tidak ditemukan, membaca dari environment variable sistem")
	}

	maxEditJam, _ := strconv.Atoi(getEnvOrDefault("MAX_EDIT_REKAM_MEDIS_JAM", "48"))
	if maxEditJam <= 0 {
		maxEditJam = 48
	}

	maxEditRalanJam, _ := strconv.Atoi(getEnvOrDefault("MAX_EDIT_REKAM_MEDIS_RALAN_JAM", "24"))
	if maxEditRalanJam <= 0 {
		maxEditRalanJam = 24
	}

	maxEditRanapJam := maxEditJam
	if envRanap := strings.TrimSpace(os.Getenv("MAX_EDIT_REKAM_MEDIS_RANAP_JAM")); envRanap != "" {
		if parsed, err := strconv.Atoi(envRanap); err == nil && parsed > 0 {
			maxEditRanapJam = parsed
		}
	}

	loginRateLimitEnabled := true
	if envVal := os.Getenv("LOGIN_RATE_LIMIT_ENABLED"); envVal != "" {
		if parsed, err := strconv.ParseBool(envVal); err == nil {
			loginRateLimitEnabled = parsed
		}
	}

	loginRateLimitRate, _ := strconv.Atoi(getEnvOrDefault("LOGIN_RATE_LIMIT_RATE", "10"))
	if loginRateLimitRate <= 0 {
		loginRateLimitRate = 10
	}

	loginRateLimitWindow, _ := strconv.Atoi(getEnvOrDefault("LOGIN_RATE_LIMIT_WINDOW_MINUTES", "1"))
	if loginRateLimitWindow <= 0 {
		loginRateLimitWindow = 1
	}

	parseKodeSlice := func(envKey string) []string {
		raw := strings.TrimSpace(os.Getenv(envKey))
		var result []string
		if raw != "" {
			seen := make(map[string]struct{})
			for _, k := range strings.Split(raw, ",") {
				if kTrim := strings.TrimSpace(k); kTrim != "" {
					if _, exists := seen[kTrim]; !exists {
						seen[kTrim] = struct{}{}
						result = append(result, kTrim)
					}
				}
			}
		}
		return result
	}

	kodePenjaminKunciBayar := parseKodeSlice("KODE_PENJAMIN_KUNCI_BAYAR")
	if len(kodePenjaminKunciBayar) == 0 {
		kodePenjaminKunciBayar = []string{"BPJ"}
	}

	rawAllowedIPs := strings.TrimSpace(os.Getenv("ALLOWED_IPS"))
	var allowedIPs []string
	if rawAllowedIPs != "" {
		for _, ip := range strings.Split(rawAllowedIPs, ",") {
			if trimmed := strings.TrimSpace(ip); trimmed != "" {
				allowedIPs = append(allowedIPs, trimmed)
			}
		}
	}

	cfg := &Config{
		AppEnv:                      getEnvOrDefault("APP_ENV", "development"),
		AppPort:                     getEnvOrDefault("APP_PORT", "8082"),
		AppName:                     getEnvOrDefault("APP_NAME", "erm-dokter"),
		DBHost:                      os.Getenv("DB_HOST"),
		DBPort:                      getEnvOrDefault("DB_PORT", "3306"),
		DBUser:                      os.Getenv("DB_USER"),
		DBPass:                      os.Getenv("DB_PASSWORD"),
		DBName:                      os.Getenv("DB_NAME"),
		JWTSecret:                   os.Getenv("JWT_SECRET"),
		UserKey:                     os.Getenv("USER_KEY"),
		PasswordKey:                 os.Getenv("PASSWORD_KEY"),
		EncryptionKey:               os.Getenv("ENCRYPTION_KEY"),
		CORSOrigin:                  getEnvOrDefault("CORS_ORIGIN", "*"),
		MaxEditRekamMedisJam:        maxEditJam,
		MaxEditRekamMedisRalanJam:   maxEditRalanJam,
		MaxEditRekamMedisRanapJam:   maxEditRanapJam,
		KodePenjaminKunciBayar:      kodePenjaminKunciBayar,
		KodeDepoFarmasi:             parseKodeSlice("KODE_DEPO_FARMASI"),
		URLBerkasDigital:            os.Getenv("URL_BERKAS_DIGITAL"),
		ServiceAPIKey:               strings.TrimSpace(os.Getenv("SERVICE_API_KEY")),
		KodeBerkasLabPK:             parseKodeSlice("KODE_BERKAS_LAB_PK"),
		KodeBerkasLabPA:             parseKodeSlice("KODE_BERKAS_LAB_PA"),
		KodeBerkasLabMB:             parseKodeSlice("KODE_BERKAS_LAB_MB"),
		LogFormat:                   getEnvOrDefault("LOG_FORMAT", "json"),
		LogLevel:                    getEnvOrDefault("LOG_LEVEL", "info"),
		LogFilePath:                 getEnvOrDefault("LOG_FILE_PATH", "logs/app.log"),
		LoginRateLimitEnabled:       loginRateLimitEnabled,
		LoginRateLimitRate:          loginRateLimitRate,
		LoginRateLimitWindowMinutes: loginRateLimitWindow,
		EKLAIMBaseURL:               strings.TrimSpace(os.Getenv("EKLAIM_BASE_URL")),
		EKLAIMEncryptionKey:         strings.TrimSpace(os.Getenv("EKLAIM_ENCRYPTION_KEY")),
		EKLAIMKodeRS:                strings.TrimSpace(os.Getenv("EKLAIM_KODE_RS")),
		EKLAIMKodeTarif:             getEnvOrDefault("EKLAIM_KODE_TARIF", "BP"),
		EKLAIMDefaultCoderNIK:       getEnvOrDefault("EKLAIM_NIK_CODER", "1234567890123456"),
		URLAntreanPoli:              strings.TrimSpace(os.Getenv("URL_ANTREAN_POLI")),
		AllowedIPs:                  allowedIPs,
		TrustedProxies:              parseKodeSlice("TRUSTED_PROXIES"),
	}
	return cfg
}

func (c *Config) Validate() error {
	switch strings.ToLower(strings.TrimSpace(c.AppEnv)) {
	case "development", "staging", "production", "test":
	default:
		return fmt.Errorf("environment variable APP_ENV tidak valid: %q (gunakan development, staging, production, atau test)", c.AppEnv)
	}

	required := []struct {
		key string
		val string
	}{
		{"DB_HOST", c.DBHost},
		{"DB_USER", c.DBUser},
		{"DB_NAME", c.DBName},
		{"JWT_SECRET", c.JWTSecret},
		{"USER_KEY", c.UserKey},
		{"PASSWORD_KEY", c.PasswordKey},
		{"ENCRYPTION_KEY", c.EncryptionKey},
		{"URL_BERKAS_DIGITAL", c.URLBerkasDigital},
	}
	for _, item := range required {
		if item.val == "" {
			return fmt.Errorf("environment variable %s wajib diisi", item.key)
		}
	}
	if !hasNonEmptyEntry(c.KodeBerkasLabPA) {
		return fmt.Errorf("environment variable KODE_BERKAS_LAB_PA wajib diisi")
	}
	if !hasNonEmptyEntry(c.KodeDepoFarmasi) {
		return fmt.Errorf("environment variable KODE_DEPO_FARMASI wajib diisi")
	}
	if err := validateIPOrCIDRList("ALLOWED_IPS", c.AllowedIPs); err != nil {
		return err
	}
	if err := validateIPOrCIDRList("TRUSTED_PROXIES", c.TrustedProxies); err != nil {
		return err
	}
	if c.IsProduction() {
		if !hasNonEmptyEntry(c.AllowedIPs) {
			return fmt.Errorf("environment variable ALLOWED_IPS wajib diisi pada mode production")
		}
	}
	return nil
}

func hasNonEmptyEntry(entries []string) bool {
	for _, entry := range entries {
		if strings.TrimSpace(entry) != "" {
			return true
		}
	}
	return false
}

func validateIPOrCIDRList(envName string, entries []string) error {
	for _, raw := range entries {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, err := netip.ParsePrefix(trimmed); err == nil {
			continue
		}
		if _, err := netip.ParseAddr(trimmed); err == nil {
			continue
		}
		return fmt.Errorf("environment variable %s mengandung format IP/CIDR tidak valid: %q", envName, trimmed)
	}
	return nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
