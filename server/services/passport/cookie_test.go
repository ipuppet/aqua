package passport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ipuppet/aqua/server/pkg/infra/models"
)

func newCookieTestRouter(handler gin.HandlerFunc, cookieDomain ...string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	domain := ""
	if len(cookieDomain) > 0 {
		domain = cookieDomain[0]
	}
	mw := authCookieMiddleware(func() models.AuthConfig {
		return models.AuthConfig{CookieDomain: domain}
	})
	r.POST("/v1/auth/token", mw, handler)
	r.POST("/v1/auth/login/password", mw, handler)
	r.POST("/v1/auth/logout", mw, handler)
	return r
}

func TestLoginAndRefreshSetHttpOnlyCookieAndHideToken(t *testing.T) {
	r := newCookieTestRouter(func(c *gin.Context) {
		var body map[string]any
		_ = c.ShouldBindJSON(&body)
		if got, _ := body[refreshTokenBodyField].(string); got != "" {
			t.Fatalf("token endpoint must ignore refresh token from request body, got %q", got)
		}
		c.JSON(http.StatusOK, gin.H{"accessToken": "at-1", "refreshToken": "rt-1", "exp": "123"})
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/token", strings.NewReader(`{"refreshToken":"spoofed"}`))
	req.Host = "admin.example.com"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if _, leaked := body[refreshTokenBodyField]; leaked {
		t.Fatalf("refresh token leaked in response body: %s", w.Body.String())
	}
	if body["accessToken"] != "at-1" {
		t.Fatalf("access token should remain in body, got %v", body["accessToken"])
	}
	cookies := w.Result().Cookies()
	var refresh *http.Cookie
	for _, c := range cookies {
		if c.Name == refreshCookieName {
			refresh = c
		}
	}
	if refresh == nil || refresh.Value != "rt-1" {
		t.Fatalf("expected refresh cookie rt-1, got %#v", cookies)
	}
	if !refresh.HttpOnly || !refresh.Secure || refresh.SameSite != http.SameSiteLaxMode || refresh.Path != "/" {
		t.Fatalf("unexpected cookie attributes: %#v", refresh)
	}
	if refresh.MaxAge != refreshCookieMaxAge {
		t.Fatalf("expected MaxAge %d, got %d", refreshCookieMaxAge, refresh.MaxAge)
	}
}

func TestTokenRequestInjectsRefreshCookieAndClearsOnFailure(t *testing.T) {
	var received string
	r := newCookieTestRouter(func(c *gin.Context) {
		var body map[string]any
		_ = c.ShouldBindJSON(&body)
		received, _ = body[refreshTokenBodyField].(string)
		if received == "rt-fail" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "expired"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"accessToken": "at-2", "refreshToken": "rt-2", "exp": "456"})
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/token", strings.NewReader(`{"accessToken":"old","refreshToken":"spoofed"}`))
	req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "rt-cookie"})
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if received != "rt-cookie" {
		t.Fatalf("expected cookie refresh token to override body, got %q", received)
	}
	cookies := w.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == refreshCookieName {
			found = true
			if c.Value != "rt-2" || !c.HttpOnly {
				t.Fatalf("unexpected refreshed cookie: %#v", c)
			}
		}
	}
	if !found {
		t.Fatalf("expected Set-Cookie for rotated refresh token")
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/auth/token", strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "rt-fail"})
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
	var cleared *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == refreshCookieName {
			cleared = c
		}
	}
	if cleared == nil || cleared.MaxAge >= 0 || cleared.Value != "" {
		t.Fatalf("expected refresh cookie to be cleared, got %#v", cleared)
	}
}

func TestLogoutInjectsCookieAndAccessTokenAndClearsCookie(t *testing.T) {
	var gotCookie, gotAccess string
	r := newCookieTestRouter(func(c *gin.Context) {
		var body map[string]any
		_ = c.ShouldBindJSON(&body)
		gotCookie, _ = body[refreshTokenBodyField].(string)
		gotAccess, _ = body["accessToken"].(string)
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "rt-logout"})
	req.Header.Set("Authorization", "Bearer at-logout")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if gotCookie != "rt-logout" || gotAccess != "at-logout" {
		t.Fatalf("expected refresh and access token injected, got %q / %q", gotCookie, gotAccess)
	}
	cleared := false
	for _, c := range w.Result().Cookies() {
		if c.Name == refreshCookieName && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatalf("expected logout to clear refresh cookie")
	}
}

func TestRefreshCookieDomainAndSecureByRequestHost(t *testing.T) {
	r := newCookieTestRouter(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"accessToken": "at", "refreshToken": "rt", "exp": "1"})
	}, ".example.com")
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login/password", strings.NewReader(`{}`))
	req.Host = "admin.example.com"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var c *http.Cookie
	for _, got := range w.Result().Cookies() {
		if got.Name == refreshCookieName {
			c = got
		}
	}
	if c == nil || (c.Domain != "example.com" && c.Domain != ".example.com") || !c.Secure {
		t.Fatalf("expected domain .example.com + Secure, got %#v", c)
	}

	r = newCookieTestRouter(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"accessToken": "at", "refreshToken": "rt", "exp": "1"})
	})
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/login/password", strings.NewReader(`{}`))
	req.Host = "localhost:8081"
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	for _, got := range w.Result().Cookies() {
		if got.Name == refreshCookieName {
			if got.Domain != "" || got.Secure {
				t.Fatalf("localhost should use host-only non-Secure cookie, got %#v", got)
			}
			return
		}
	}
	t.Fatalf("expected refresh cookie for localhost")
}
