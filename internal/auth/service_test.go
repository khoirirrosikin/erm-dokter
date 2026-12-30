package auth_test

import (
	"context"
	"errors"
	"testing"

	"erm-dokter/internal/auth"
	"erm-dokter/internal/pkg/logger"
	"erm-dokter/internal/shared/apperror"
)

type mockAuthRepository struct {
	verifikasiLoginFunc func(ctx context.Context, username, password string) (*auth.User, error)
}

func (m *mockAuthRepository) VerifikasiLogin(ctx context.Context, username, password string) (*auth.User, error) {
	if m.verifikasiLoginFunc != nil {
		return m.verifikasiLoginFunc(ctx, username, password)
	}
	return nil, nil
}

func TestLogin_EmptyUsername(t *testing.T) {
	req := auth.LoginRequest{
		Username: "",
		Password: "pass123",
	}
	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation error for empty username, got nil")
	}
	if _, exists := errs.Fields["username"]; !exists {
		t.Error("expected validation error for 'username'")
	}
}

func TestLogin_EmptyPassword(t *testing.T) {
	req := auth.LoginRequest{
		Username: "dokter1",
		Password: "",
	}
	errs := req.Validate()
	if errs == nil {
		t.Fatal("expected validation error for empty password, got nil")
	}
	if _, exists := errs.Fields["password"]; !exists {
		t.Error("expected validation error for 'password'")
	}
}

func TestLoginRequest_Sanitize(t *testing.T) {
	req := auth.LoginRequest{
		Username: "  dokter1  ",
		Password: "  secretpass  ",
	}
	req.Sanitize()
	if req.Username != "dokter1" {
		t.Errorf("expected trimmed username 'dokter1', got '%s'", req.Username)
	}
	if req.Password != "  secretpass  " {
		t.Errorf("expected password to preserve whitespace '  secretpass  ', got '%s'", req.Password)
	}
}

func TestLogin_WrongCredentials(t *testing.T) {
	repo := &mockAuthRepository{
		verifikasiLoginFunc: func(ctx context.Context, username, password string) (*auth.User, error) {
			return nil, nil
		},
	}
	log := logger.New()
	uc := auth.NewService(repo, "test-secret", log)

	_, err := uc.Login(context.Background(), auth.LoginRequest{
		Username: "dokter1",
		Password: "wrongpass",
	})
	if err == nil {
		t.Fatal("expected error for wrong credentials, got nil")
	}

	var unauthorizedErr *apperror.UnauthorizedError
	if !errors.As(err, &unauthorizedErr) {
		t.Fatalf("expected *apperror.UnauthorizedError, got %T", err)
	}

	if unauthorizedErr.Message != "Username atau password salah" {
		t.Errorf("expected client message 'Username atau password salah', got '%s'", unauthorizedErr.Message)
	}
	expectedLogDetail := "Kredensial login tidak cocok untuk username 'dokter1'"
	if unauthorizedErr.LogDetail != expectedLogDetail {
		t.Errorf("expected log detail '%s', got '%s'", expectedLogDetail, unauthorizedErr.LogDetail)
	}
}

func TestLogin_Success(t *testing.T) {
	repo := &mockAuthRepository{
		verifikasiLoginFunc: func(ctx context.Context, username, password string) (*auth.User, error) {
			return &auth.User{IDUser: "DK001", NamaUser: "Dr. Budi"}, nil
		},
	}
	log := logger.New()
	uc := auth.NewService(repo, "test-secret-key-12345", log)

	resp, err := uc.Login(context.Background(), auth.LoginRequest{
		Username: "dokter1",
		Password: "pass123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil || resp.Token == "" {
		t.Fatal("expected response with token")
	}
	if resp.KodeDokter != "DK001" {
		t.Errorf("expected KodeDokter=DK001, got %s", resp.KodeDokter)
	}
}

func TestLogin_DatabaseError(t *testing.T) {
	repo := &mockAuthRepository{
		verifikasiLoginFunc: func(ctx context.Context, username, password string) (*auth.User, error) {
			return nil, errors.New("connection refused")
		},
	}
	log := logger.New()
	uc := auth.NewService(repo, "test-secret", log)

	_, err := uc.Login(context.Background(), auth.LoginRequest{
		Username: "dokter1",
		Password: "pass123",
	})
	if err == nil {
		t.Fatal("expected error for database failure, got nil")
	}

	var unauthorizedErr *apperror.UnauthorizedError
	if errors.As(err, &unauthorizedErr) {
		t.Error("database error should NOT be an UnauthorizedError")
	}
}
