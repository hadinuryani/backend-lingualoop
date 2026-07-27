package auth

import (
	"context"
	"errors"
	"testing"

	"backend-lingualoop/pkg/jwt"
	"backend-lingualoop/pkg/security"
)

// Mock Repository

type mockRepository struct {
	user *User
	err  error
}

func (m *mockRepository) FindByIdentifier(ctx context.Context, identifier string) (*User, error) {
	return m.user, m.err
}

// Mock JWT Manager

type mockJWTManager struct {
	token string
	err   error
}

func (m *mockJWTManager) GenerateToken(userID, email, username, role string) (string, error) {
	return m.token, m.err
}

func (m *mockJWTManager) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return nil, nil // tidak dipakai di service test
}

// Helper: buat user aktif dengan password yang sudah di-hash

func activeUser(password string) *User {
	hash, _ := security.HashPassword(password)
	return &User{
		ID:           "user-123",
		Email:        "test@example.com",
		Username:     "testuser",
		PasswordHash: hash,
		FullName:     "Test User",
		Role:         "admin",
		AvatarURL:    "https://example.com/avatar.png",
		IsActive:     true,
	}
}

func inactiveUser(password string) *User {
	hash, _ := security.HashPassword(password)
	u := activeUser(password)
	u.PasswordHash = hash
	u.IsActive = false
	return u
}

// Tests

func TestLogin_Success(t *testing.T) {
	password := "correct-password"
	user := activeUser(password)

	svc := NewService(
		&mockRepository{user: user},
		&mockJWTManager{token: "mocked-jwt-token"},
	)

	resp, err := svc.Login(context.Background(), LoginRequest{
		Username: "testuser",
		Password: password,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
	if resp.Token != "mocked-jwt-token" {
		t.Errorf("expected token=mocked-jwt-token, got %s", resp.Token)
	}
	if resp.User.ID != "user-123" {
		t.Errorf("expected user ID=user-123, got %s", resp.User.ID)
	}
	if resp.User.Email != "test@example.com" {
		t.Errorf("expected email=test@example.com, got %s", resp.User.Email)
	}
	if resp.User.Role != "admin" {
		t.Errorf("expected role=admin, got %s", resp.User.Role)
	}
	if resp.User.AvatarURL != "https://example.com/avatar.png" {
		t.Errorf("expected avatar URL, got %s", resp.User.AvatarURL)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	svc := NewService(
		&mockRepository{user: nil, err: nil}, // user nil = tidak ditemukan
		&mockJWTManager{token: "token"},
	)

	_, err := svc.Login(context.Background(), LoginRequest{
		Username: "ghost",
		Password: "any",
	})

	if !errors.Is(err, ErrInvalidCreds) {
		t.Errorf("expected ErrInvalidCreds, got %v", err)
	}
}

func TestLogin_DatabaseError(t *testing.T) {
	svc := NewService(
		&mockRepository{user: nil, err: errors.New("connection refused")},
		&mockJWTManager{token: "token"},
	)

	_, err := svc.Login(context.Background(), LoginRequest{
		Username: "user",
		Password: "pass",
	})

	if !errors.Is(err, ErrSystemFail) {
		t.Errorf("expected ErrSystemFail, got %v", err)
	}
}

func TestLogin_AccountDisabled(t *testing.T) {
	password := "password123"
	user := inactiveUser(password)

	svc := NewService(
		&mockRepository{user: user},
		&mockJWTManager{token: "token"},
	)

	_, err := svc.Login(context.Background(), LoginRequest{
		Username: "testuser",
		Password: password,
	})

	if !errors.Is(err, ErrAccountDisabled) {
		t.Errorf("expected ErrAccountDisabled, got %v", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	user := activeUser("correct-password")

	svc := NewService(
		&mockRepository{user: user},
		&mockJWTManager{token: "token"},
	)

	_, err := svc.Login(context.Background(), LoginRequest{
		Username: "testuser",
		Password: "wrong-password",
	})

	if !errors.Is(err, ErrInvalidCreds) {
		t.Errorf("expected ErrInvalidCreds, got %v", err)
	}
}

func TestLogin_JWTGenerationFails(t *testing.T) {
	password := "password123"
	user := activeUser(password)

	svc := NewService(
		&mockRepository{user: user},
		&mockJWTManager{token: "", err: errors.New("jwt internal error")},
	)

	_, err := svc.Login(context.Background(), LoginRequest{
		Username: "testuser",
		Password: password,
	})

	if !errors.Is(err, ErrSessionFail) {
		t.Errorf("expected ErrSessionFail, got %v", err)
	}
}

func TestLogin_ResponseUserFieldsAreCorrect(t *testing.T) {
	password := "pass"
	user := activeUser(password)
	user.AvatarURL = "" // test user tanpa avatar

	svc := NewService(
		&mockRepository{user: user},
		&mockJWTManager{token: "tok"},
	)

	resp, err := svc.Login(context.Background(), LoginRequest{
		Username: "testuser",
		Password: password,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.User.AvatarURL != "" {
		t.Errorf("expected empty AvatarURL, got %q", resp.User.AvatarURL)
	}
	if !resp.User.IsActive {
		t.Error("expected IsActive=true")
	}
	if resp.User.FullName != "Test User" {
		t.Errorf("expected FullName=Test User, got %q", resp.User.FullName)
	}
}
