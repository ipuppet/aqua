package iam

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ipuppet/aqua/server/pkg/infra/config"
)

const (
	refreshCookieName     = "refresh_token"
	refreshCookieMaxAge   = 7 * 24 * 60 * 60
	logoutAccessTokenHdr  = "Authorization"
	refreshTokenBodyField = "refreshToken"
)

// authCookieMiddleware keeps the refresh token in an HttpOnly cookie instead of
// returning it to JavaScript. The cookie is injected into /v1/auth/token requests
// and stripped from login/refresh response bodies.
func authCookieMiddleware(authConfigProvider config.AuthConfigProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		isToken := strings.HasSuffix(path, "/v1/auth/token")
		isLogin := strings.HasSuffix(path, "/v1/auth/login/password")
		isLogout := strings.HasSuffix(path, "/v1/auth/logout")
		if !isToken && !isLogin && !isLogout {
			c.Next()
			return
		}

		refreshToken, _ := c.Cookie(refreshCookieName)
		cookieDomain := ""
		if authConfigProvider != nil {
			cookieDomain = strings.TrimSpace(authConfigProvider().CookieDomain)
		}
		if isToken || isLogout {
			payload := readJSONBody(c)
			if isToken {
				// The cookie is the only accepted source for the refresh token.
				if refreshToken != "" {
					payload[refreshTokenBodyField] = refreshToken
				} else {
					delete(payload, refreshTokenBodyField)
				}
			}
			if isLogout {
				if refreshToken != "" {
					payload[refreshTokenBodyField] = refreshToken
				}
				if _, exists := payload["accessToken"]; !exists {
					if bearer := bearerToken(c.GetHeader(logoutAccessTokenHdr)); bearer != "" {
						payload["accessToken"] = bearer
					}
				}
			}
			replaceJSONBody(c, payload)
		}

		writer := &authCookieWriter{ResponseWriter: c.Writer, status: http.StatusOK, cookieDomain: cookieDomain}
		c.Writer = writer
		c.Next()
		writer.finish(c, isToken, isLogin, isLogout)
	}
}

func readJSONBody(c *gin.Context) map[string]any {
	payload := make(map[string]any)
	if c.Request.Body == nil {
		return payload
	}
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bytes.TrimSpace(raw)) == 0 {
		return payload
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload == nil {
		return make(map[string]any)
	}
	return payload
}

func replaceJSONBody(c *gin.Context, payload map[string]any) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	c.Request.ContentLength = int64(len(body))
	c.Request.Header.Set("Content-Type", "application/json")
}

func bearerToken(value string) string {
	if !strings.HasPrefix(value, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(value, "Bearer "))
}

type authCookieWriter struct {
	gin.ResponseWriter
	status       int
	buf          bytes.Buffer
	cookieDomain string
}

func (w *authCookieWriter) WriteHeader(code int) {
	w.status = code
}

func (w *authCookieWriter) WriteHeaderNow() {
	// The real header is written after the body has been adjusted.
}

func (w *authCookieWriter) Write(data []byte) (int, error) {
	return w.buf.Write(data)
}

func (w *authCookieWriter) WriteString(s string) (int, error) {
	return w.buf.WriteString(s)
}

func (w *authCookieWriter) Flush() {}

func (w *authCookieWriter) Status() int { return w.status }

func (w *authCookieWriter) Size() int { return w.buf.Len() }

func (w *authCookieWriter) Written() bool { return w.status != 0 }

func (w *authCookieWriter) finish(c *gin.Context, isToken, isLogin, isLogout bool) {
	body := w.buf.Bytes()
	if w.status >= http.StatusOK && w.status < http.StatusMultipleChoices && (isToken || isLogin) {
		var payload map[string]any
		if json.Unmarshal(body, &payload) == nil {
			if token := takeRefreshToken(payload); token != "" {
				setRefreshCookie(c, token, w.cookieDomain)
			}
			if adjusted, err := json.Marshal(payload); err == nil {
				body = adjusted
			}
		}
	} else if isToken && (w.status < http.StatusOK || w.status >= http.StatusMultipleChoices) {
		clearRefreshCookie(c, w.cookieDomain)
	}
	if isLogout {
		clearRefreshCookie(c, w.cookieDomain)
	}

	h := w.Header()
	h.Del("Content-Length")
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.ResponseWriter.WriteHeader(w.status)
	if len(body) > 0 {
		_, _ = w.ResponseWriter.Write(body)
	}
}

func takeRefreshToken(payload map[string]any) string {
	if value, ok := payload[refreshTokenBodyField].(string); ok {
		delete(payload, refreshTokenBodyField)
		return value
	}
	if data, ok := payload["data"].(map[string]any); ok {
		if value, ok := data[refreshTokenBodyField].(string); ok {
			delete(data, refreshTokenBodyField)
			return value
		}
	}
	return ""
}

func setRefreshCookie(c *gin.Context, value, domain string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookieName,
		Value:    value,
		Path:     "/",
		Domain:   domain,
		MaxAge:   refreshCookieMaxAge,
		HttpOnly: true,
		Secure:   requestIsSecure(c),
		SameSite: http.SameSiteLaxMode,
	})
}

func clearRefreshCookie(c *gin.Context, domain string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/",
		Domain:   domain,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   requestIsSecure(c),
		SameSite: http.SameSiteLaxMode,
	})
}

func requestIsSecure(c *gin.Context) bool {
	if c.Request.TLS != nil {
		return true
	}
	proto := strings.TrimSpace(strings.Split(c.GetHeader("X-Forwarded-Proto"), ",")[0])
	if strings.EqualFold(proto, "https") {
		return true
	}
	// Fail closed on plain HTTP to public hostnames: a TLS proxy that forgets
	// X-Forwarded-Proto must not silently downgrade the refresh cookie. Loopback
	// and private-network hosts keep working for the local/LAN HTTP demo.
	return !isLocalOrPrivateHost(requestHost(c))
}

func requestHost(c *gin.Context) string {
	host := c.Request.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.ToLower(strings.Trim(strings.TrimSpace(host), "[]"))
}

func isLocalOrPrivateHost(host string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}
