package iam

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
	req.Header.Set("X-Forwarded-Proto", "https")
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

func refreshCookieFrom(w *httptest.ResponseRecorder) *http.Cookie {
	for _, got := range w.Result().Cookies() {
		if got.Name == refreshCookieName {
			return got
		}
	}
	return nil
}

func TestRefreshCookieDomainAndSecureByRequestProto(t *testing.T) {
	loginRouter := func(domain ...string) *gin.Engine {
		return newCookieTestRouter(func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"accessToken": "at", "refreshToken": "rt", "exp": "1"})
		}, domain...)
	}
	login := func(t *testing.T, scheme, host, proto string, domain ...string) *http.Cookie {
		t.Helper()
		target := scheme + "://" + host + "/v1/auth/login/password"
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(`{}`))
		req.Host = host
		req.Header.Set("Content-Type", "application/json")
		if proto != "" {
			req.Header.Set("X-Forwarded-Proto", proto)
		}
		w := httptest.NewRecorder()
		loginRouter(domain...).ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", target, w.Code)
		}
		cookie := refreshCookieFrom(w)
		if cookie == nil {
			t.Fatalf("expected refresh cookie for %s (host %s, proto %q), got none", target, host, proto)
		}
		return cookie
	}

	cases := []struct {
		name       string
		scheme     string
		host       string
		proto      string
		domain     []string
		wantDomain string
		wantSecure bool
	}{
		{name: "https via proxy with cookie domain", scheme: "http", host: "admin.example.com", proto: "https", domain: []string{".example.com"}, wantDomain: ".example.com", wantSecure: true},
		{name: "direct TLS on public host", scheme: "https", host: "admin.example.com", wantSecure: true},
		{name: "public host without forwarded proto fails closed", scheme: "http", host: "admin.example.com", wantSecure: true},
		{name: "public host with explicit http proto fails closed", scheme: "http", host: "admin.example.com", proto: "http", wantSecure: true},
		{name: "localhost over http", scheme: "http", host: "localhost:8081", proto: "http", wantSecure: false},
		{name: "private ip over http", scheme: "http", host: "192.168.1.8:8081", proto: "http", wantSecure: false},
		{name: "private ip without forwarded proto", scheme: "http", host: "10.0.0.5:8081", wantSecure: false},
		{name: "private ip over https via proxy", scheme: "http", host: "192.168.1.8:8081", proto: "https", wantSecure: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cookie := login(t, tc.scheme, tc.host, tc.proto, tc.domain...)
			if cookie.Secure != tc.wantSecure {
				t.Fatalf("Secure = %v, want %v (cookie %#v)", cookie.Secure, tc.wantSecure, cookie)
			}
			if tc.wantDomain != "" {
				if cookie.Domain != tc.wantDomain && cookie.Domain != strings.TrimPrefix(tc.wantDomain, ".") {
					t.Fatalf("Domain = %q, want %q", cookie.Domain, tc.wantDomain)
				}
			} else if cookie.Domain != "" {
				t.Fatalf("expected host-only cookie, got Domain %q", cookie.Domain)
			}
		})
	}
}
