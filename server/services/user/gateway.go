package user

import (
	"crypto/rsa"

	"github.com/gin-gonic/gin"

	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/rbac"
	"github.com/ipuppet/aqua/server/pkg/transport/middleware"
)

func registerGatewayRoutes(engine *gin.Engine, publicKey *rsa.PublicKey, rbacReader rbac.Reader, store cache.Store, gatewayHandler gin.HandlerFunc) {
	if engine == nil || gatewayHandler == nil {
		return
	}

	me := engine.Group("/v1/users/me")
	me.Use(middleware.Authenticate(publicKey, store))
	me.Any("", gatewayHandler)
	me.Any("/*any", gatewayHandler)

	users := engine.Group("/v1/users")
	users.Use(middleware.Authenticate(publicKey, store))
	users.Use(middleware.RequireAnyPermission(rbacReader, "user.manager"))
	users.Any("", gatewayHandler)
	users.Any("/search", gatewayHandler)
	users.PUT("/:uid", gatewayHandler)
	users.Any("/:uid/roles", gatewayHandler)
	users.Any("/:uid/roles/*any", gatewayHandler)
	users.Any("/:uid/permissions", gatewayHandler)

	engine.GET("/v1/users/:uid", gatewayHandler)

	roles := engine.Group("/v1/roles")
	roles.Use(middleware.Authenticate(publicKey, store))
	roles.Use(middleware.RequireAnyPermission(rbacReader, "rbac.manager"))
	roles.Any("", gatewayHandler)
	roles.Any("/*any", gatewayHandler)

	permissions := engine.Group("/v1/permissions")
	permissions.Use(middleware.Authenticate(publicKey, store))
	permissions.Use(middleware.RequireAnyPermission(rbacReader, "rbac.manager"))
	permissions.Any("", gatewayHandler)
	permissions.Any("/*any", gatewayHandler)
}
