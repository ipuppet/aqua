package mono_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Ensures the path sets that mono merges onto one Gin engine do not panic on registration.
// Handlers are stubs; this only validates route tree compatibility across services.
func TestMergedHTTPRoutesDoNotConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	engine.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
		_, _ = c.Writer.Write([]byte("pang"))
	})

	mountAdmin := func(e *gin.Engine) {
		e.DELETE("/v1/cache", stub)
		e.GET("/v1/files/images/:module", stub)
		e.POST("/v1/files/images/:module", stub)
		e.DELETE("/v1/files/images/*path", stub)
	}
	mountPassport := func(e *gin.Engine) {
		e.Any("/v1/auth/login/password", stub)
		e.Any("/v1/auth/token", stub)
		e.Any("/v1/auth/logout", stub)
		e.Any("/v1/auth/register", stub)
		e.Any("/v1/auth/verify/email", stub)
		e.Any("/v1/auth/password/forgot", stub)
		e.Any("/v1/auth/password/reset", stub)
		e.Any("/v1/sessions", stub)
		e.Any("/v1/sessions/*any", stub)
		e.Any("/v1/users/:uid/sessions", stub)
		e.Any("/v1/users/:uid/sessions/*any", stub)
	}
	mountUser := func(e *gin.Engine) {
		e.Any("/v1/users/me", stub)
		e.Any("/v1/users/me/*any", stub)
		e.Any("/v1/users", stub)
		e.Any("/v1/users/search", stub)
		e.PUT("/v1/users/:uid", stub)
		e.Any("/v1/users/:uid/roles", stub)
		e.Any("/v1/users/:uid/roles/*any", stub)
		e.Any("/v1/users/:uid/permissions", stub)
		e.GET("/v1/users/:uid", stub)
		e.Any("/v1/roles", stub)
		e.Any("/v1/roles/*any", stub)
		e.Any("/v1/permissions", stub)
		e.Any("/v1/permissions/*any", stub)
	}
	mountBlog := func(e *gin.Engine) {
		e.GET("/v1/articles", stub)
		e.GET("/v1/articles/:aid", stub)
		e.GET("/v1/search", stub)
		e.GET("/v1/archive", stub)
		e.GET("/v1/tags", stub)
		e.GET("/v1/tags/:id/articles", stub)
		e.GET("/v1/about", stub)
		e.GET("/v1/comments/articles/:aid", stub)
		e.GET("/v1/comments/:id/children", stub)
		e.POST("/v1/comments/articles/:aid", stub)
		e.POST("/v1/articles", stub)
		e.GET("/v1/articles/:aid/edit", stub)
		e.PUT("/v1/articles/:aid", stub)
		e.DELETE("/v1/articles/:aid", stub)
		e.POST("/v1/tags", stub)
		e.PUT("/v1/tags/:id", stub)
		e.DELETE("/v1/tags/:id", stub)
		e.PUT("/v1/about", stub)
		e.GET("/v1/stats/access/:day", stub)
		e.POST("/v1/search/reindex", stub)
	}
	require.NotPanics(t, func() {
		mountAdmin(engine)
		mountPassport(engine)
		mountUser(engine)
		mountBlog(engine)
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "pang", w.Body.String())

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodDelete, "/v1/cache"},
		{http.MethodGet, "/v1/files/images/blog"},
		{http.MethodPost, "/v1/files/images/blog"},
		{http.MethodDelete, "/v1/files/images/blog/2025/cover.png"},
		{http.MethodPost, "/v1/auth/login/password"},
		{http.MethodPost, "/v1/auth/token"},
		{http.MethodPost, "/v1/auth/logout"},
		{http.MethodPost, "/v1/auth/register"},
		{http.MethodPost, "/v1/auth/verify/email"},
		{http.MethodPost, "/v1/auth/password/forgot"},
		{http.MethodPost, "/v1/auth/password/reset"},
		{http.MethodGet, "/v1/sessions"},
		{http.MethodDelete, "/v1/sessions/1"},
		{http.MethodGet, "/v1/users/1/sessions"},
		{http.MethodDelete, "/v1/users/1/sessions/2"},
		{http.MethodGet, "/v1/users/me"},
		{http.MethodPut, "/v1/users/me"},
		{http.MethodGet, "/v1/users/me/menu"},
		{http.MethodGet, "/v1/users/me/structure"},
		{http.MethodGet, "/v1/users"},
		{http.MethodGet, "/v1/users/search?query=alice"},
		{http.MethodGet, "/v1/users/1"},
		{http.MethodPut, "/v1/users/1"},
		{http.MethodGet, "/v1/users/1/roles"},
		{http.MethodPost, "/v1/users/1/roles"},
		{http.MethodDelete, "/v1/users/1/roles/2"},
		{http.MethodGet, "/v1/users/1/permissions"},
		{http.MethodGet, "/v1/roles"},
		{http.MethodPost, "/v1/roles"},
		{http.MethodPut, "/v1/roles/1"},
		{http.MethodDelete, "/v1/roles/1"},
		{http.MethodGet, "/v1/roles/1/permissions"},
		{http.MethodPost, "/v1/roles/1/permissions/2"},
		{http.MethodDelete, "/v1/roles/1/permissions/2"},
		{http.MethodGet, "/v1/permissions"},
		{http.MethodPost, "/v1/permissions"},
		{http.MethodPut, "/v1/permissions/1"},
		{http.MethodDelete, "/v1/permissions/1"},
		{http.MethodGet, "/v1/articles"},
		{http.MethodPost, "/v1/articles"},
		{http.MethodGet, "/v1/articles/1"},
		{http.MethodGet, "/v1/articles/1/edit"},
		{http.MethodPut, "/v1/articles/1"},
		{http.MethodDelete, "/v1/articles/1"},
		{http.MethodGet, "/v1/tags"},
		{http.MethodPost, "/v1/tags"},
		{http.MethodPut, "/v1/tags/1"},
		{http.MethodDelete, "/v1/tags/1"},
		{http.MethodGet, "/v1/tags/1/articles"},
		{http.MethodGet, "/v1/comments/articles/1"},
		{http.MethodPost, "/v1/comments/articles/1"},
		{http.MethodGet, "/v1/comments/1/children"},
		{http.MethodGet, "/v1/search?query=hello"},
		{http.MethodPost, "/v1/search/reindex"},
		{http.MethodGet, "/v1/archive"},
		{http.MethodGet, "/v1/about"},
		{http.MethodPut, "/v1/about"},
		{http.MethodGet, "/v1/stats/access/2025-01-01"},
	}
	for _, rt := range routes {
		req := httptest.NewRequest(rt.method, rt.path, nil)
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		require.Equal(t, http.StatusNoContent, w.Code, "%s %s should be routed", rt.method, rt.path)
	}
}

func stub(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
