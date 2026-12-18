package passport

import (
	"crypto/rsa"

	"github.com/gin-gonic/gin"

	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/infra/config"
	"github.com/ipuppet/aqua/server/pkg/rbac"
	"github.com/ipuppet/aqua/server/pkg/transport/middleware"
)

func registerGatewayRoutes(engine *gin.Engine, publicKey *rsa.PublicKey, rbacReader rbac.Reader, store cache.Store, authConfigProvider config.AuthConfigProvider, gatewayHandler gin.HandlerFunc) {
	if engine == nil || gatewayHandler == nil {
		return
	}

	cookieMiddleware := authCookieMiddleware(authConfigProvider)
	engine.Any("/api/login/password", cookieMiddleware, gatewayHandler)
	engine.Any("/api/token", cookieMiddleware, gatewayHandler)
	engine.Any("/api/logout", cookieMiddleware, gatewayHandler)
	engine.Any("/api/register", gatewayHandler)
	engine.Any("/api/verify/email", gatewayHandler)
	engine.Any("/api/password/forgot", gatewayHandler)
	engine.Any("/api/password/reset", gatewayHandler)

	sessions := engine.Group("/api/sessions")
	sessions.Use(middleware.Authenticate(publicKey, store))
	sessions.Any("", gatewayHandler)
	sessions.Any("/*any", gatewayHandler)

	adminSessions := engine.Group("/api/users")
	adminSessions.Use(middleware.Authenticate(publicKey, store))
	adminSessions.Use(middleware.RequireAnyPermission(rbacReader, "user.manager"))
	adminSessions.Any("/:uid/sessions", gatewayHandler)
	adminSessions.Any("/:uid/sessions/*any", gatewayHandler)
}
