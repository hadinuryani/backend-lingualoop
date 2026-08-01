package jwt

import (
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
)

// --- Helper ---

func newTestManager() Manager {
	return NewManager("test-secret-key-lingualoop", 1)
}

// --- TestNewManager ---

func TestNewManager_DefaultExpiration(t *testing.T) {
	m := NewManager("secret", 0).(*manager)
	if m.expirationHours != 24 {
		t.Errorf("expected default expirationHours=24, got %d", m.expirationHours)
	}
}

func TestNewManager_NegativeExpiration(t *testing.T) {
	m := NewManager("secret", -5).(*manager)
	if m.expirationHours != 24 {
		t.Errorf("expected default expirationHours=24 for negative input, got %d", m.expirationHours)
	}
}

func TestNewManager_CustomExpiration(t *testing.T) {
	m := NewManager("secret", 48).(*manager)
	if m.expirationHours != 48 {
		t.Errorf("expected expirationHours=48, got %d", m.expirationHours)
	}
}

// --- TestGenerateToken ---

func TestGenerateToken_Success(t *testing.T) {
	m := newTestManager()

	token, err := m.GenerateToken("user-123", "test@example.com", "johndoe", "admin")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestGenerateToken_DifferentInputsProduceDifferentTokens(t *testing.T) {
	m := newTestManager()

	token1, _ := m.GenerateToken("user-1", "a@a.com", "userA", "admin")
	token2, _ := m.GenerateToken("user-2", "b@b.com", "userB", "teacher")

	if token1 == token2 {
		t.Error("expected different tokens for different inputs")
	}
}

// --- TestValidateToken ---

func TestValidateToken_Success(t *testing.T) {
	m := newTestManager()

	token, _ := m.GenerateToken("user-123", "test@example.com", "johndoe", "admin")

	claims, err := m.ValidateToken(token)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if claims.UserID != "user-123" {
		t.Errorf("expected UserID=user-123, got %s", claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected Email=test@example.com, got %s", claims.Email)
	}
	if claims.Username != "johndoe" {
		t.Errorf("expected Username=johndoe, got %s", claims.Username)
	}
	if claims.Role != "admin" {
		t.Errorf("expected Role=admin, got %s", claims.Role)
	}
	if claims.Issuer != "lingualoop" {
		t.Errorf("expected Issuer=lingualoop, got %s", claims.Issuer)
	}
	if claims.Subject != "user-123" {
		t.Errorf("expected Subject=user-123, got %s", claims.Subject)
	}
}

func TestValidateToken_EmptyToken(t *testing.T) {
	m := newTestManager()

	_, err := m.ValidateToken("")
	if err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestValidateToken_InvalidTokenString(t *testing.T) {
	m := newTestManager()

	_, err := m.ValidateToken("ini.bukan.jwt.yang.valid")
	if err == nil {
		t.Fatal("expected error for invalid token string")
	}
}

func TestValidateToken_WrongSecret(t *testing.T) {
	generator := NewManager("secret-A", 1)
	validator := NewManager("secret-B", 1)

	token, _ := generator.GenerateToken("user-1", "a@a.com", "user", "admin")

	_, err := validator.ValidateToken(token)
	if err == nil {
		t.Fatal("expected error when validating with wrong secret")
	}
}

func TestValidateToken_ExpiredToken(t *testing.T) {
	// Buat manager dengan expiration 0 tidak bisa karena default ke 24h,
	// jadi kita buat token manual yang sudah expired.
	secret := "test-secret"
	m := NewManager(secret, 1)

	now := time.Now()
	claims := Claims{
		UserID:   "user-expired",
		Email:    "expired@test.com",
		Username: "expired",
		Role:     "admin",
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:    "lingualoop",
			Subject:   "user-expired",
			IssuedAt:  gojwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: gojwt.NewNumericDate(now.Add(-1 * time.Hour)), // sudah expired 1 jam lalu
		},
	}

	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	signedToken, _ := token.SignedString([]byte(secret))

	_, err := m.ValidateToken(signedToken)
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestValidateToken_TamperedToken(t *testing.T) {
	m := newTestManager()

	token, _ := m.GenerateToken("user-1", "a@a.com", "user", "admin")

	// Ubah karakter terakhir dari token untuk mensimulasikan tampering
	tampered := token[:len(token)-1] + "X"

	_, err := m.ValidateToken(tampered)
	if err == nil {
		t.Fatal("expected error for tampered token")
	}
}

func TestValidateToken_WrongSigningMethod(t *testing.T) {
	// Buat token dengan signing method "none" (unsafe, tapi untuk test)
	claims := Claims{
		UserID:   "user-1",
		Email:    "a@a.com",
		Username: "user",
		Role:     "admin",
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:  "lingualoop",
			Subject: "user-1",
		},
	}

	token := gojwt.NewWithClaims(gojwt.SigningMethodNone, claims)
	signedToken, _ := token.SignedString(gojwt.UnsafeAllowNoneSignatureType)

	m := newTestManager()
	_, err := m.ValidateToken(signedToken)
	if err == nil {
		t.Fatal("expected error for token with 'none' signing method")
	}
}

func TestValidateToken_ExpirationIsCorrect(t *testing.T) {
	hours := 6
	m := NewManager("secret", hours)

	token, _ := m.GenerateToken("user-1", "a@a.com", "user", "admin")
	claims, err := m.ValidateToken(token)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Periksa bahwa expiry kurang lebih hours jam dari sekarang
	expectedExpiry := time.Now().Add(time.Duration(hours) * time.Hour)
	diff := claims.ExpiresAt.Time.Sub(expectedExpiry)
	if diff < -5*time.Second || diff > 5*time.Second {
		t.Errorf("expiry time off by %v, expected roughly %v", diff, expectedExpiry)
	}
}

// --- TestGenerateAndValidate Roundtrip (table-driven) ---

func TestGenerateAndValidate_Roundtrip(t *testing.T) {
	tests := []struct {
		name     string
		userID   string
		email    string
		username string
		role     string
	}{
		{"admin user", "uid-1", "admin@school.com", "admin01", "admin"},
		{"teacher user", "uid-2", "guru@school.com", "teacher01", "teacher"},
		{"student user", "uid-3", "siswa@school.com", "student01", "student"},
		{"user with unicode", "uid-4", "名前@school.com", "ユーザー", "admin"},
		{"user with empty email", "uid-5", "", "nomail", "admin"},
	}

	m := newTestManager()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := m.GenerateToken(tt.userID, tt.email, tt.username, tt.role)
			if err != nil {
				t.Fatalf("GenerateToken failed: %v", err)
			}

			claims, err := m.ValidateToken(token)
			if err != nil {
				t.Fatalf("ValidateToken failed: %v", err)
			}

			if claims.UserID != tt.userID {
				t.Errorf("UserID: got %q, want %q", claims.UserID, tt.userID)
			}
			if claims.Email != tt.email {
				t.Errorf("Email: got %q, want %q", claims.Email, tt.email)
			}
			if claims.Username != tt.username {
				t.Errorf("Username: got %q, want %q", claims.Username, tt.username)
			}
			if claims.Role != tt.role {
				t.Errorf("Role: got %q, want %q", claims.Role, tt.role)
			}
		})
	}
}
