package routes_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"erm-dokter/internal/auth"
	"erm-dokter/internal/berkasdigital"
	"erm-dokter/internal/diagnosa"
	"erm-dokter/internal/docs"
	"erm-dokter/internal/health"
	"erm-dokter/internal/laboratorium"
	"erm-dokter/internal/master"
	"erm-dokter/internal/obat"
	"erm-dokter/internal/pasien"
	"erm-dokter/internal/pemeriksaan"
	"erm-dokter/internal/penilaianmedis"
	"erm-dokter/internal/pkg/crypto"
	"erm-dokter/internal/pkg/token"
	"erm-dokter/internal/radiologi"
	"erm-dokter/internal/rawatinap"
	"erm-dokter/internal/rawatjalan"
	"erm-dokter/internal/resep"
	"erm-dokter/internal/resumepasien"
	"erm-dokter/internal/routes"
	"erm-dokter/internal/rujukaninternal"
	"erm-dokter/internal/shared"
	"erm-dokter/internal/tindakan"
)

func TestRouteConfig_SetupAndBuildHandler(t *testing.T) {
	routeCfg := routes.NewRouteConfig(
		health.NewHandler(),
		docs.NewHandler(),
		auth.NewHandler(nil),
		master.NewHandler(nil),
		obat.NewHandler(nil, "key"),
		rawatjalan.NewHandler(nil, "key"),
		rawatinap.NewHandler(nil, "key"),
		pemeriksaan.NewHandler(nil, "key"),
		resep.NewHandler(nil, "key"),
		rujukaninternal.NewHandler(nil, "key"),
		penilaianmedis.NewHandler(nil, "key"),
		tindakan.NewHandler(nil, "key"),
		laboratorium.NewHandler(nil, "key"),
		radiologi.NewHandler(nil, "key"),
		berkasdigital.NewHandler(nil, "key"),
		resumepasien.NewHandler(nil, "key"),
		pasien.NewHandler(nil, "key"),
		diagnosa.NewHandler(nil, "key"),
		"test-jwt-secret",
		"test-service-api-key",
		"development",
		[]string{"198.51.100.10", "198.51.100.20"},
	)

	routeCfg.Setup()

	handler := routeCfg.BuildHandler("*")
	if handler == nil {
		t.Fatal("Expected non-nil http.Handler")
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200 on /health, got %d", rr.Code)
	}

	rateLimitHit := false
	routeCfg.LoginRateLimitMiddleware = func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			rateLimitHit = true
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}
	routeCfg.Mux = http.NewServeMux()
	routeCfg.Setup()
	handlerWithRateLimit := routeCfg.BuildHandler("*")

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	loginRR := httptest.NewRecorder()
	handlerWithRateLimit.ServeHTTP(loginRR, loginReq)

	if !rateLimitHit {
		t.Errorf("Expected LoginRateLimitMiddleware to be executed on /api/v1/auth/login")
	}
	if loginRR.Code != http.StatusTooManyRequests {
		t.Errorf("Expected status 429 on /api/v1/auth/login, got %d", loginRR.Code)
	}
}

func TestRouteConfig_Production_IPWhitelistAndDocsBlocking(t *testing.T) {
	routeCfg := routes.NewRouteConfig(
		health.NewHandler(),
		docs.NewHandler(),
		auth.NewHandler(nil),
		master.NewHandler(nil),
		obat.NewHandler(nil, "key"),
		rawatjalan.NewHandler(nil, "key"),
		rawatinap.NewHandler(nil, "key"),
		pemeriksaan.NewHandler(nil, "key"),
		resep.NewHandler(nil, "key"),
		rujukaninternal.NewHandler(nil, "key"),
		penilaianmedis.NewHandler(nil, "key"),
		tindakan.NewHandler(nil, "key"),
		laboratorium.NewHandler(nil, "key"),
		radiologi.NewHandler(nil, "key"),
		berkasdigital.NewHandler(nil, "key"),
		resumepasien.NewHandler(nil, "key"),
		pasien.NewHandler(nil, "key"),
		diagnosa.NewHandler(nil, "key"),
		"test-jwt-secret",
		"test-service-api-key",
		"production",
		[]string{"198.51.100.10", "198.51.100.20"},
	)

	routeCfg.Setup()
	handler := routeCfg.BuildHandler("*")

	reqHealth := httptest.NewRequest(http.MethodGet, "/health", nil)
	reqHealth.RemoteAddr = "10.0.0.99:12345"
	recHealth := httptest.NewRecorder()
	handler.ServeHTTP(recHealth, reqHealth)
	if recHealth.Code != http.StatusOK {
		t.Errorf("Expected /health status 200 in production, got %d", recHealth.Code)
	}

	reqAllowed := httptest.NewRequest(http.MethodGet, "/api/v1/master/poli", nil)
	reqAllowed.RemoteAddr = "198.51.100.10:54321"
	recAllowed := httptest.NewRecorder()
	handler.ServeHTTP(recAllowed, reqAllowed)
	if recAllowed.Code == http.StatusForbidden {
		t.Errorf("Allowed IP 198.51.100.10 should not be forbidden, got 403")
	}

	reqBlocked := httptest.NewRequest(http.MethodGet, "/api/v1/master/poli", nil)
	reqBlocked.RemoteAddr = "203.0.113.99:54321"
	recBlocked := httptest.NewRecorder()
	handler.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusForbidden {
		t.Errorf("Disallowed IP should receive 403 Forbidden, got %d", recBlocked.Code)
	}

	reqDocsAllowed := httptest.NewRequest(http.MethodGet, "/docs", nil)
	reqDocsAllowed.RemoteAddr = "198.51.100.10:54321"
	recDocsAllowed := httptest.NewRecorder()
	handler.ServeHTTP(recDocsAllowed, reqDocsAllowed)
	if recDocsAllowed.Code != http.StatusNotFound {
		t.Errorf("Expected /docs in production to return 404 Not Found, got %d", recDocsAllowed.Code)
	}

	reqDocsSpec := httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil)
	reqDocsSpec.RemoteAddr = "198.51.100.20:54321"
	recDocsSpec := httptest.NewRecorder()
	handler.ServeHTTP(recDocsSpec, reqDocsSpec)
	if recDocsSpec.Code != http.StatusNotFound {
		t.Errorf("Expected /docs/openapi.yaml in production to return 404 Not Found, got %d", recDocsSpec.Code)
	}
}

func TestRouteConfig_Development_DocsEnabled(t *testing.T) {
	routeCfg := routes.NewRouteConfig(
		health.NewHandler(),
		docs.NewHandler(),
		auth.NewHandler(nil),
		master.NewHandler(nil),
		obat.NewHandler(nil, "key"),
		rawatjalan.NewHandler(nil, "key"),
		rawatinap.NewHandler(nil, "key"),
		pemeriksaan.NewHandler(nil, "key"),
		resep.NewHandler(nil, "key"),
		rujukaninternal.NewHandler(nil, "key"),
		penilaianmedis.NewHandler(nil, "key"),
		tindakan.NewHandler(nil, "key"),
		laboratorium.NewHandler(nil, "key"),
		radiologi.NewHandler(nil, "key"),
		berkasdigital.NewHandler(nil, "key"),
		resumepasien.NewHandler(nil, "key"),
		pasien.NewHandler(nil, "key"),
		diagnosa.NewHandler(nil, "key"),
		"test-jwt-secret",
		"test-service-api-key",
		"development",
		[]string{"198.51.100.10", "198.51.100.20"},
	)

	routeCfg.Setup()
	handler := routeCfg.BuildHandler("*")

	reqDocs := httptest.NewRequest(http.MethodGet, "/docs", nil)
	recDocs := httptest.NewRecorder()
	handler.ServeHTTP(recDocs, reqDocs)
	if recDocs.Code != http.StatusOK {
		t.Errorf("Expected /docs in development to return 200 OK, got %d", recDocs.Code)
	}
}

func TestRouteConfig_EffectiveClientIPProxies_SeparatedFromAllowedIPs(t *testing.T) {
	t.Run("Production with empty TrustedProxies defaults to loopback and ignores AllowedIPs", func(t *testing.T) {
		cfg := &routes.RouteConfig{
			AppEnv:     "production",
			AllowedIPs: []string{"192.168.40.0/24", "198.51.100.10"},
		}
		got := cfg.EffectiveClientIPProxies()
		if len(got) != 2 || got[0] != "127.0.0.0/8" || got[1] != "::1/128" {
			t.Fatalf("expected loopback fallback [127.0.0.0/8 ::1/128], got %v", got)
		}
	})

	t.Run("Explicit TrustedProxies used exclusively without AllowedIPs", func(t *testing.T) {
		cfg := &routes.RouteConfig{
			AppEnv:         "production",
			AllowedIPs:     []string{"192.168.40.0/24"},
			TrustedProxies: []string{" 10.10.0.5 ", ""},
		}
		got := cfg.EffectiveClientIPProxies()
		if len(got) != 1 || got[0] != "10.10.0.5" {
			t.Fatalf("expected [10.10.0.5], got %v", got)
		}
	})
}

type stubDiagnosaService struct {
	diagnosa.Service
	onDaftar   func(ctx context.Context) (*diagnosa.DaftarDiagnosaProsedurResponse, error)
	onSimulasi func(ctx context.Context) (*diagnosa.SimulasiEklaimResponse, error)
}

func (s *stubDiagnosaService) DaftarDiagnosaProsedur(ctx context.Context, noRawat string, status shared.StatusLanjut) (*diagnosa.DaftarDiagnosaProsedurResponse, error) {
	if s.onDaftar != nil {
		return s.onDaftar(ctx)
	}
	return &diagnosa.DaftarDiagnosaProsedurResponse{}, nil
}

func (s *stubDiagnosaService) SimulasiEklaim(ctx context.Context, kodeDokter, noRawat string, statusLanjut shared.StatusLanjut, req diagnosa.SimulasiEklaimRequest) (*diagnosa.SimulasiEklaimResponse, error) {
	if s.onSimulasi != nil {
		return s.onSimulasi(ctx)
	}
	return &diagnosa.SimulasiEklaimResponse{}, nil
}

type stubBerkasService struct {
	berkasdigital.Service
}

func (s *stubBerkasService) GetMasterBerkas(ctx context.Context) ([]berkasdigital.MasterBerkasDigital, error) {
	return []berkasdigital.MasterBerkasDigital{}, nil
}

type deadlineRecordingResponseWriter struct {
	*httptest.ResponseRecorder
	writeDeadlineCalled bool
	writeDeadline       time.Time
}

func (w *deadlineRecordingResponseWriter) SetWriteDeadline(deadline time.Time) error {
	w.writeDeadlineCalled = true
	w.writeDeadline = deadline
	return nil
}

func TestRouteConfig_SimulasiEklaim_ExtendedTimeoutAndWriteDeadline(t *testing.T) {
	const (
		jwtSecret = "0123456789abcdef0123456789abcdef"
		encKey    = "0123456789abcdef0123456789abcdef"
	)

	encNoRawat, err := crypto.Encrypt("2026/12/30/000001", encKey)
	if err != nil {
		t.Fatalf("failed to encrypt no_rawat: %v", err)
	}

	jwtToken, err := token.GenerateToken("D001", "dr. Tester", jwtSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	var simulasiDeadline time.Time
	var simulasiHasDeadline bool
	var daftarDeadline time.Time
	var daftarHasDeadline bool

	diagSvc := &stubDiagnosaService{
		onSimulasi: func(ctx context.Context) (*diagnosa.SimulasiEklaimResponse, error) {
			simulasiDeadline, simulasiHasDeadline = ctx.Deadline()
			return &diagnosa.SimulasiEklaimResponse{}, nil
		},
		onDaftar: func(ctx context.Context) (*diagnosa.DaftarDiagnosaProsedurResponse, error) {
			daftarDeadline, daftarHasDeadline = ctx.Deadline()
			return &diagnosa.DaftarDiagnosaProsedurResponse{}, nil
		},
	}

	routeCfg := routes.NewRouteConfig(
		health.NewHandler(),
		docs.NewHandler(),
		auth.NewHandler(nil),
		master.NewHandler(nil),
		obat.NewHandler(nil, encKey),
		rawatjalan.NewHandler(nil, encKey),
		rawatinap.NewHandler(nil, encKey),
		pemeriksaan.NewHandler(nil, encKey),
		resep.NewHandler(nil, encKey),
		rujukaninternal.NewHandler(nil, encKey),
		penilaianmedis.NewHandler(nil, encKey),
		tindakan.NewHandler(nil, encKey),
		laboratorium.NewHandler(nil, encKey),
		radiologi.NewHandler(nil, encKey),
		berkasdigital.NewHandler(&stubBerkasService{}, encKey),
		resumepasien.NewHandler(nil, encKey),
		pasien.NewHandler(nil, encKey),
		diagnosa.NewHandler(diagSvc, encKey),
		jwtSecret,
		"test-service-api-key",
		"development",
		nil,
	)
	routeCfg.Setup()
	handler := routeCfg.BuildHandler("*")

	t.Run("Simulasi E-Klaim uses >= 65s timeout and extends ResponseController write deadline", func(t *testing.T) {
		before := time.Now()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/diagnosa/ralan/"+encNoRawat+"/simulasi-eklaim", bytes.NewBufferString(`{}`))
		req.Header.Set("Authorization", "Bearer "+jwtToken)
		req.Header.Set("Content-Type", "application/json")

		rec := &deadlineRecordingResponseWriter{ResponseRecorder: httptest.NewRecorder()}
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (body: %s)", rec.Code, rec.Body.String())
		}
		if !simulasiHasDeadline {
			t.Fatal("expected context deadline on SimulasiEklaim")
		}
		ctxTimeout := simulasiDeadline.Sub(before)
		if ctxTimeout < 64*time.Second {
			t.Errorf("expected SimulasiEklaim context timeout >= 65s, got %v", ctxTimeout)
		}
		if !rec.writeDeadlineCalled {
			t.Fatal("expected http.ResponseController.SetWriteDeadline to be called for SimulasiEklaim")
		}
		writeTimeout := rec.writeDeadline.Sub(before)
		if writeTimeout < 65*time.Second {
			t.Errorf("expected write deadline >= 65s (exceeding server 35s WriteTimeout), got %v", writeTimeout)
		}
	})

	t.Run("Non-Simulasi diagnosa route keeps default 30s timeout and does not extend write deadline", func(t *testing.T) {
		before := time.Now()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/diagnosa/ralan/"+encNoRawat, nil)
		req.Header.Set("Authorization", "Bearer "+jwtToken)

		rec := &deadlineRecordingResponseWriter{ResponseRecorder: httptest.NewRecorder()}
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d (body: %s)", rec.Code, rec.Body.String())
		}
		if !daftarHasDeadline {
			t.Fatal("expected context deadline on DaftarDiagnosaProsedur")
		}
		ctxTimeout := daftarDeadline.Sub(before)
		if ctxTimeout > 31*time.Second || ctxTimeout < 25*time.Second {
			t.Errorf("expected default ~30s timeout on DaftarDiagnosaProsedur, got %v", ctxTimeout)
		}
		if rec.writeDeadlineCalled {
			t.Errorf("expected SetWriteDeadline not to be called on standard diagnosa route")
		}
	})

	t.Run("Real http.Server WriteTimeout is overridden by SetWriteDeadline on SimulasiEklaim", func(t *testing.T) {
		diagSvc.onSimulasi = func(ctx context.Context) (*diagnosa.SimulasiEklaimResponse, error) {
			time.Sleep(250 * time.Millisecond)
			return &diagnosa.SimulasiEklaimResponse{}, nil
		}

		srv := httptest.NewUnstartedServer(handler)
		srv.Config.WriteTimeout = 100 * time.Millisecond
		srv.Start()
		defer srv.Close()

		req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/diagnosa/ralan/"+encNoRawat+"/simulasi-eklaim", bytes.NewBufferString(`{}`))
		if err != nil {
			t.Fatalf("failed to create request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+jwtToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("expected request exceeding short server WriteTimeout to succeed via SetWriteDeadline, got err: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
		}
	})
}

func TestRouteConfig_BerkasDigitalStream_NotWrappedByTimeoutMiddleware(t *testing.T) {
	const (
		jwtSecret = "0123456789abcdef0123456789abcdef"
		encKey    = "0123456789abcdef0123456789abcdef"
	)

	jwtToken, err := token.GenerateToken("D001", "dr. Tester", jwtSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	timeoutCalled := false
	routeCfg := routes.NewRouteConfig(
		health.NewHandler(),
		docs.NewHandler(),
		auth.NewHandler(nil),
		master.NewHandler(nil),
		obat.NewHandler(nil, encKey),
		rawatjalan.NewHandler(nil, encKey),
		rawatinap.NewHandler(nil, encKey),
		pemeriksaan.NewHandler(nil, encKey),
		resep.NewHandler(nil, encKey),
		rujukaninternal.NewHandler(nil, encKey),
		penilaianmedis.NewHandler(nil, encKey),
		tindakan.NewHandler(nil, encKey),
		laboratorium.NewHandler(nil, encKey),
		radiologi.NewHandler(nil, encKey),
		berkasdigital.NewHandler(&stubBerkasService{}, encKey),
		resumepasien.NewHandler(nil, encKey),
		pasien.NewHandler(nil, encKey),
		diagnosa.NewHandler(nil, encKey),
		jwtSecret,
		"test-service-api-key",
		"development",
		nil,
	)
	routeCfg.TimeoutMiddleware = func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			timeoutCalled = true
			next(w, r)
		}
	}
	routeCfg.Setup()
	handler := routeCfg.BuildHandler("*")

	// Streaming endpoint must bypass 30s TimeoutMiddleware
	streamReq := httptest.NewRequest(http.MethodGet, "/api/v1/berkas-digital/invalid-token", nil)
	streamReq.Header.Set("Authorization", "Bearer "+jwtToken)
	streamRec := httptest.NewRecorder()
	handler.ServeHTTP(streamRec, streamReq)

	if timeoutCalled {
		t.Fatalf("expected GET /api/v1/berkas-digital/{id_berkas} NOT to be wrapped by TimeoutMiddleware")
	}

	// Master berkas digital endpoint should still use TimeoutMiddleware
	masterReq := httptest.NewRequest(http.MethodGet, "/api/v1/master/berkas-digital", nil)
	masterReq.Header.Set("Authorization", "Bearer "+jwtToken)
	masterRec := httptest.NewRecorder()
	handler.ServeHTTP(masterRec, masterReq)

	if !timeoutCalled {
		t.Fatalf("expected GET /api/v1/master/berkas-digital to be wrapped by TimeoutMiddleware")
	}
	if masterRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /api/v1/master/berkas-digital, got %d", masterRec.Code)
	}
}
