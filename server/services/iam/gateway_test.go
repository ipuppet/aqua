package iam

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestRegisterGatewayRoutes guards the Gin route precedence between the static
// /v1/users/me and /v1/users/search segments and the /v1/users/:uid parameter.
func TestRegisterGatewayRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	stub := func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	}
	require.NotPanics(t, func() {
		registerGatewayRoutes(engine, nil, nil, nil, nil, stub)
	})

	tests := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/v1/users/me", http.StatusUnauthorized},
		{http.MethodGet, "/v1/users/search?query=alice", http.StatusUnauthorized},
		{http.MethodGet, "/v1/users/1", http.StatusNoContent},
		{http.MethodGet, "/v1/users/1/sessions", http.StatusUnauthorized},
	}
	for _, tc := range tests {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		require.Equal(t, tc.status, rec.Code, "%s %s", tc.method, tc.path)
	}
}
