package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend-lingualoop/pkg/response"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// Helper: membuat gin context untuk test

func setupRoleTestRouter(allowedRoles ...string) *gin.Engine {
	router := gin.New()
	router.Use(RequireRole(allowedRoles...))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})
	return router
}

func performRequest(router *gin.Engine, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	router.ServeHTTP(w, req)
	return w
}

// Tests: RequireRole

func TestRequireRole_NoRoleInContext(t *testing.T) {
	router := setupRoleTestRouter("admin")
	w := performRequest(router, "GET", "/test")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", w.Code)
	}
}

func TestRequireRole_AllowedRole(t *testing.T) {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(CtxRole, "admin")
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performRequest(router, "GET", "/test")

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestRequireRole_ForbiddenRole(t *testing.T) {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(CtxRole, "student")
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performRequest(router, "GET", "/test")

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}

	var resp response.DefaultResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Success {
		t.Error("expected success=false")
	}
}

func TestRequireRole_MultipleAllowedRoles(t *testing.T) {
	tests := []struct {
		name         string
		userRole     string
		allowedRoles []string
		wantStatus   int
	}{
		{"admin allowed", "admin", []string{"admin", "teacher"}, http.StatusOK},
		{"teacher allowed", "teacher", []string{"admin", "teacher"}, http.StatusOK},
		{"student forbidden", "student", []string{"admin", "teacher"}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Set(CtxRole, tt.userRole)
				c.Next()
			})
			router.Use(RequireRole(tt.allowedRoles...))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "ok"})
			})

			w := performRequest(router, "GET", "/test")

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

func TestRequireRole_InvalidRoleType(t *testing.T) {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(CtxRole, 12345) // bukan string
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performRequest(router, "GET", "/test")

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500 for invalid role type, got %d", w.Code)
	}
}

func TestRequireRole_CaseSensitive(t *testing.T) {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(CtxRole, "Admin") // capital A
		c.Next()
	})
	router.Use(RequireRole("admin")) // lowercase
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	w := performRequest(router, "GET", "/test")

	// Role matching seharusnya case-sensitive
	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403 for case-mismatched role, got %d", w.Code)
	}
}

func TestRequireRole_HandlerNotCalledOnForbidden(t *testing.T) {
	handlerCalled := false

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(CtxRole, "student")
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/test", func(c *gin.Context) {
		handlerCalled = true
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	performRequest(router, "GET", "/test")

	if handlerCalled {
		t.Error("handler should not be called when role is forbidden")
	}
}
