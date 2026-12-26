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
	engine.Any("/v1/auth/login/password", cookieMiddleware, gatewayHandler)
	engine.Any("/v1/auth/token", cookieMiddleware, gatewayHandler)
	engine.Any("/v1/auth/logout", cookieMiddleware, gatewayHandler)
	engine.Any("/v1/auth/register", gatewayHandler)
	engine.Any("/v1/auth/verify/email", gatewayHandler)
	engine.Any("/v1/auth/password/forgot", gatewayHandler)
	engine.Any("/v1/auth/password/reset", gatewayHandler)

	sessions := engine.Group("/v1/sessions")
	sessions.Use(middleware.Authenticate(publicKey, store))
	sessions.Any("", gatewayHandler)
	sessions.Any("/*any", gatewayHandler)

	adminSessions := engine.Group("/v1/users")
	adminSessions.Use(middleware.Authenticate(publicKey, store))
	adminSessions.Use(middleware.RequireAnyPermission(rbacReader, "user.manager"))
	adminSessions.Any("/:uid/sessions", gatewayHandler)
	adminSessions.Any("/:uid/sessions/*any", gatewayHandler)
}
