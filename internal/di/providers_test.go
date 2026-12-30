package di_test

import (
	"database/sql"
	"reflect"
	"testing"

	"erm-dokter/internal/config"
	"erm-dokter/internal/di"
	"erm-dokter/internal/pkg/logger"
)

func inspectHandlerServiceIntField(t *testing.T, handler any, fieldName string) int {
	t.Helper()

	hv := reflect.ValueOf(handler)
	if !hv.IsValid() || hv.IsNil() {
		t.Fatalf("handler is nil")
	}

	structVal := hv.Elem()
	var svcField reflect.Value
	for i := 0; i < structVal.NumField(); i++ {
		f := structVal.Field(i)
		if f.Kind() == reflect.Interface && !f.IsNil() {
			svcField = f
			break
		}
	}
	if !svcField.IsValid() {
		t.Fatalf("handler %T has nil/missing service field", handler)
	}

	svcImpl := svcField.Elem()
	if svcImpl.Kind() == reflect.Ptr {
		svcImpl = svcImpl.Elem()
	}

	f := svcImpl.FieldByName(fieldName)
	if !f.IsValid() {
		t.Fatalf("service %s on handler %T missing field %q", svcImpl.Type(), handler, fieldName)
	}

	return int(f.Int())
}

func TestProvideRouteConfig_WiresAllHandlersCleanly(t *testing.T) {
	var db *sql.DB

	cfg := &config.Config{
		AppEnv:                      "test",
		JWTSecret:                   "0123456789abcdef0123456789abcdef",
		EncryptionKey:               "0123456789abcdef0123456789abcdef",
		ServiceAPIKey:               "test-service-key",
		MaxEditRekamMedisJam:        48,
		MaxEditRekamMedisRalanJam:   24,
		MaxEditRekamMedisRanapJam:   48,
		KodeDepoFarmasi:             []string{"DPRJ", "DPRI"},
		URLBerkasDigital:            "http://simrs.local/webapps/berkasrawat/",
		URLAntreanPoli:              "http://simrs.local/antrean",
		LoginRateLimitRate:          5,
		LoginRateLimitWindowMinutes: 1,
		LoginRateLimitEnabled:       true,
	}

	rc := di.ProvideRouteConfig(db, cfg, logger.New())
	if rc == nil {
		t.Fatal("expected non-nil RouteConfig")
	}
	if rc.MasterHandler == nil || rc.DiagnosaHandler == nil || rc.PenilaianMedisHandler == nil || rc.LaboratoriumHandler == nil {
		t.Fatalf("expected handlers to be wired, got Master=%v Diagnosa=%v PenilaianMedis=%v Lab=%v",
			rc.MasterHandler, rc.DiagnosaHandler, rc.PenilaianMedisHandler, rc.LaboratoriumHandler)
	}
}

func TestProvideRouteConfig_WiresMaxEditRalanAndRanapLimits(t *testing.T) {
	tests := []struct {
		name              string
		maxEditLegacy     int
		maxEditRalan      int
		maxEditRanap      int
		expectedRalanJam  int
		expectedRanapJam  int
	}{
		{
			name:             "Custom Ralan and Ranap edit limits",
			maxEditLegacy:    48,
			maxEditRalan:     18,
			maxEditRanap:     72,
			expectedRalanJam: 18,
			expectedRanapJam: 72,
		},
		{
			name:             "Default SATUSEHAT Kemenkes limits when zero (Ralan 24h, Ranap 48h)",
			maxEditLegacy:    0,
			maxEditRalan:     0,
			maxEditRanap:     0,
			expectedRalanJam: 24,
			expectedRanapJam: 48,
		},
		{
			name:             "Legacy MaxEditRekamMedisJam fallback applies only to Ranap, Ralan stays 24h",
			maxEditLegacy:    36,
			maxEditRalan:     0,
			maxEditRanap:     0,
			expectedRalanJam: 24,
			expectedRanapJam: 36,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var db *sql.DB
			cfg := &config.Config{
				AppEnv:                      "test",
				JWTSecret:                   "0123456789abcdef0123456789abcdef",
				EncryptionKey:               "0123456789abcdef0123456789abcdef",
				ServiceAPIKey:               "test-service-key",
				MaxEditRekamMedisJam:        tc.maxEditLegacy,
				MaxEditRekamMedisRalanJam:   tc.maxEditRalan,
				MaxEditRekamMedisRanapJam:   tc.maxEditRanap,
				KodeDepoFarmasi:             []string{"DPRJ", "DPRI"},
				URLBerkasDigital:            "http://simrs.local/webapps/berkasrawat/",
				URLAntreanPoli:              "http://simrs.local/antrean",
				LoginRateLimitRate:          5,
				LoginRateLimitWindowMinutes: 1,
				LoginRateLimitEnabled:       true,
			}

			rc := di.ProvideRouteConfig(db, cfg, logger.New())

			ralanOnlyModules := []struct {
				name    string
				handler any
			}{
				{"rawatjalan", rc.RawatJalanHandler},
				{"rujukaninternal", rc.RujukanInternalHandler},
			}
			for _, m := range ralanOnlyModules {
				if got := inspectHandlerServiceIntField(t, m.handler, "maxEditJam"); got != tc.expectedRalanJam {
					t.Errorf("%s: expected maxEditJam=%d, got %d", m.name, tc.expectedRalanJam, got)
				}
			}

			dualModules := []struct {
				name    string
				handler any
			}{
				{"pemeriksaan", rc.PemeriksaanHandler},
				{"penilaianmedis", rc.PenilaianMedisHandler},
				{"diagnosa", rc.DiagnosaHandler},
				{"resumepasien", rc.ResumePasienHandler},
				{"resep", rc.ResepHandler},
				{"laboratorium", rc.LaboratoriumHandler},
				{"radiologi", rc.RadiologiHandler},
			}
			for _, m := range dualModules {
				if got := inspectHandlerServiceIntField(t, m.handler, "maxEditJam"); got != tc.expectedRanapJam {
					t.Errorf("%s: expected maxEditJam (Ranap)=%d, got %d", m.name, tc.expectedRanapJam, got)
				}
				if got := inspectHandlerServiceIntField(t, m.handler, "maxEditRalanJam"); got != tc.expectedRalanJam {
					t.Errorf("%s: expected maxEditRalanJam=%d, got %d", m.name, tc.expectedRalanJam, got)
				}
			}
		})
	}
}
