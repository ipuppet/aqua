package blog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestRegisterGatewayRoutes guards the public article and search routes, which
// share prefixes with authenticated management routes.
func TestRegisterGatewayRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	stub := func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
	require.NotPanics(t, func() {
		registerGatewayRoutes(engine, nil, nil, nil, stub)
	})

	tests := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/v1/articles/1", http.StatusNoContent},
		{http.MethodGet, "/v1/articles/1/edit", http.StatusUnauthorized},
		{http.MethodGet, "/v1/search?query=hello", http.StatusNoContent},
		{http.MethodPost, "/v1/search/reindex", http.StatusUnauthorized},
	}
	for _, tc := range tests {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		require.Equal(t, tc.status, rec.Code, "%s %s", tc.method, tc.path)
	}
}
