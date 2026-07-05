package middleware_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/raihan-faza/scriptsea-ept/backend/gateway/api-gateway/internal/middleware"
)

const testSecret = "my-test-secret-key-123456"

func TestMain(m *testing.M) {
	os.Setenv("JWT_SECRET_KEY", testSecret)
	os.Exit(m.Run())
}

func createValidToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"session": map[string]any{
			"userId": userID,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(testSecret))
}

func createInvalidAlgorithmToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"session": map[string]any{
			"userId": userID,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	return token.SignedString(jwt.UnsafeAllowNoneSignatureType)
}

func createMissingClaimToken() (string, error) {
	claims := jwt.MapClaims{
		"session": map[string]any{
			"wrongClaim": "user-1",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(testSecret))
}

func TestValidateToken_Success(t *testing.T) {
	token, err := createValidToken("user-123")
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	userID, err := middleware.ValidateToken(token)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if userID != "user-123" {
		t.Errorf("expected user-123, got %s", userID)
	}
}

func TestValidateToken_BearerPrefix(t *testing.T) {
	token, err := createValidToken("user-123")
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	userID, err := middleware.ValidateToken("Bearer " + token)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if userID != "user-123" {
		t.Errorf("expected user-123, got %s", userID)
	}
}

func TestValidateToken_InvalidSignature(t *testing.T) {
	claims := jwt.MapClaims{"session": map[string]any{"userId": "user-123"}}
	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, _ := tokenObj.SignedString([]byte("wrong-secret"))

	_, err := middleware.ValidateToken(token)
	if err == nil {
		t.Error("expected error for invalid signature, got nil")
	}
}

func TestValidateToken_InvalidAlgorithm(t *testing.T) {
	token, err := createInvalidAlgorithmToken("user-123")
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	_, err = middleware.ValidateToken(token)
	if err == nil {
		t.Error("expected algorithm error, got nil")
	}
}

func TestValidateToken_MissingClaim(t *testing.T) {
	token, err := createMissingClaimToken()
	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	_, err = middleware.ValidateToken(token)
	if err == nil {
		t.Error("expected missing claim error, got nil")
	}
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.AuthMiddleware())
	r.GET("/test", func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not set"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})
	return r
}

func TestAuthMiddleware_HeaderSuccess(t *testing.T) {
	r := setupRouter()
	token, _ := createValidToken("user-abc")

	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthMiddleware_CookieSuccess(t *testing.T) {
	r := setupRouter()
	token, _ := createValidToken("user-cookie")

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{Name: "better-auth.session_data", Value: token})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAuthMiddleware_SecureCookieSuccess(t *testing.T) {
	r := setupRouter()
	token, _ := createValidToken("user-secure-cookie")

	req, _ := http.NewRequest("GET", "/test", nil)
	req.AddCookie(&http.Cookie{Name: "__Secure-better-auth.session_data", Value: token})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAuthMiddleware_MissingToken(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	r := setupRouter()

	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid-token-string")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}
