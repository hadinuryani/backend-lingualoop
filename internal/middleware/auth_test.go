package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend-lingualoop/pkg/jwt"
	"backend-lingualoop/pkg/response"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/gin-gonic/gin"
)

// Mock JWT Manager untuk auth middleware test

type mockJWTManager struct {
	claims *jwt.Claims
	err    error
}

func (m *mockJWTManager) GenerateToken(userID, email, username, role string) (string, error) {
	return "", nil
}

func (m *mockJWTManager) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return m.claims, m.err
}

// Helper

func validClaims() *jwt.Claims {
	return &jwt.Claims{
		UserID:   "user-123",
		Email:    "test@example.com",
		Username: "testuser",
		Role:     "admin",
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:  "lingualoop",
			Subject: "user-123",
		},
	}
}

func performAuthRequest(router *gin.Engine, authHeader string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	router.ServeHTTP(w, req)
	return w
}

// ============================================================================
// Tests: RequireAuth (tanpa database check — kita test bagian JWT saja)
//
// Catatan: RequireAuth memerlukan *sql.DB untuk cek user aktif di database.
// Karena kita tidak ingin menyiapkan database di unit test, kita hanya test
// bagian yang bisa di-test tanpa DB: parsing header dan validasi JWT.
// Untuk integration test penuh, gunakan test database.
// ============================================================================

func TestRequireAuth_NoAuthHeader(t *testing.T) {
	router := gin.New()
	router.Use(RequireAuth(&mockJWTManager{}, nil))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performAuthRequest(router, "")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}

	var resp response.DefaultResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Success {
		t.Error("expected success=false")
	}
}

func TestRequireAuth_InvalidFormat_NoBearerPrefix(t *testing.T) {
	router := gin.New()
	router.Use(RequireAuth(&mockJWTManager{}, nil))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performAuthRequest(router, "Token some-token")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestRequireAuth_InvalidFormat_BearerOnly(t *testing.T) {
	router := gin.New()
	router.Use(RequireAuth(&mockJWTManager{}, nil))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performAuthRequest(router, "Bearer")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestRequireAuth_InvalidToken(t *testing.T) {
	router := gin.New()
	router.Use(RequireAuth(&mockJWTManager{
		claims: nil,
		err:    errors.New("token tidak valid"),
	}, nil))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performAuthRequest(router, "Bearer invalid-token-string")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestRequireAuth_HandlerNotCalledOnFailure(t *testing.T) {
	handlerCalled := false

	router := gin.New()
	router.Use(RequireAuth(&mockJWTManager{}, nil))
	router.GET("/test", func(c *gin.Context) {
		handlerCalled = true
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	performAuthRequest(router, "") // no header

	if handlerCalled {
		t.Error("handler should not be called when auth fails")
	}
}

func TestRequireAuth_BearerCaseInsensitive(t *testing.T) {
	// "bearer" (lowercase) seharusnya tetap valid karena menggunakan EqualFold
	router := gin.New()
	router.Use(RequireAuth(&mockJWTManager{
		claims: nil,
		err:    errors.New("token error"), // akan tetap fail di JWT, tapi harusnya lewat parsing header
	}, nil))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performAuthRequest(router, "bearer some-token")

	// Harusnya 401 (karena JWT invalid), bukan error format
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}

	var resp response.DefaultResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	// Pesan error seharusnya tentang token invalid, bukan format
	if resp.Message == "Format token tidak valid" {
		t.Error("'bearer' (lowercase) should be accepted as valid format")
	}
}
