package middleware

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/transport/authctx"
	"github.com/ipuppet/aqua/server/pkg/transport/token"
)

func signAccessToken(t *testing.T, priv *rsa.PrivateKey, uid int, sessionID string) string {
	t.Helper()
	signed, err := token.SignToken(priv, &token.AccessTokenClaims{
		UID:       uid,
		SessionID: sessionID,
		Roles:     []string{"blog.manager"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(600 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   token.SubjectAccessToken,
		},
	})
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestAuthenticate_UnauthorizedWithoutBearer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	r := gin.New()
	r.Use(Authenticate(&priv.PublicKey, cache.NewMemoryCache()))
	r.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthenticate_WithValidTokenSetsPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	store := cache.NewMemoryCache()
	if err := store.Set(context.Background(), token.UserSessionKey(42, "sid-1"), []byte(`{"uid":42}`), time.Minute); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	signed := signAccessToken(t, priv, 42, "sid-1")

	r := gin.New()
	r.Use(Authenticate(&priv.PublicKey, store))
	r.GET("/", func(c *gin.Context) {
		tokenUser := authctx.TokenUserFromContext(c.Request.Context())
		if tokenUser == nil {
			t.Fatalf("token user should not be nil")
		}
		if tokenUser.UID != 42 {
			t.Fatalf("expected uid 42, got %d", tokenUser.UID)
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, w.Code)
	}
}

func TestAuthenticate_RejectsWhenSessionRevokedOrMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	store := cache.NewMemoryCache()
	signed := signAccessToken(t, priv, 42, "sid-revoked")
	newRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(Authenticate(&priv.PublicKey, store))
		r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
		return r
	}
	doGet := func() int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+signed)
		w := httptest.NewRecorder()
		newRouter().ServeHTTP(w, req)
		return w.Code
	}
	if code := doGet(); code != http.StatusUnauthorized {
		t.Fatalf("missing session: expected 401, got %d", code)
	}
	_ = store.Set(context.Background(), token.UserSessionKey(42, "sid-revoked"), []byte(`{"uid":42}`), time.Minute)
	if code := doGet(); code != http.StatusOK {
		t.Fatalf("live session: expected 200, got %d", code)
	}
	_ = store.Del(context.Background(), token.UserSessionKey(42, "sid-revoked"))
	if code := doGet(); code != http.StatusUnauthorized {
		t.Fatalf("revoked session: expected 401, got %d", code)
	}
}
