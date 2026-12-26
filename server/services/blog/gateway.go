package blog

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

	engine.GET("/v1/articles", gatewayHandler)
	engine.GET("/v1/articles/:aid", gatewayHandler)
	engine.GET("/v1/search", gatewayHandler)
	engine.GET("/v1/archive", gatewayHandler)
	engine.GET("/v1/tags", gatewayHandler)
	engine.GET("/v1/tags/:id/articles", gatewayHandler)
	engine.GET("/v1/about", gatewayHandler)

	engine.GET("/v1/comments/articles/:aid", gatewayHandler)
	engine.GET("/v1/comments/:id/children", gatewayHandler)

	commentWrite := engine.Group("/v1/comments/articles")
	commentWrite.Use(middleware.Authenticate(publicKey, store))
	commentWrite.POST("/:aid", gatewayHandler)

	articleWrite := engine.Group("/v1/articles")
	articleWrite.Use(middleware.Authenticate(publicKey, store))
	articleWrite.Use(middleware.RequireAnyPermission(rbacReader, "blog.manager"))
	articleWrite.POST("", gatewayHandler)
	articleWrite.GET("/:aid/edit", gatewayHandler)
	articleWrite.PUT("/:aid", gatewayHandler)
	articleWrite.DELETE("/:aid", gatewayHandler)

	tagWrite := engine.Group("/v1/tags")
	tagWrite.Use(middleware.Authenticate(publicKey, store))
	tagWrite.Use(middleware.RequireAnyPermission(rbacReader, "blog.manager"))
	tagWrite.POST("", gatewayHandler)
	tagWrite.PUT("/:id", gatewayHandler)
	tagWrite.DELETE("/:id", gatewayHandler)

	aboutWrite := engine.Group("/v1/about")
	aboutWrite.Use(middleware.Authenticate(publicKey, store))
	aboutWrite.Use(middleware.RequireAnyPermission(rbacReader, "blog.manager"))
	aboutWrite.PUT("", gatewayHandler)

	admin := engine.Group("/v1")
	admin.Use(middleware.Authenticate(publicKey, store))
	admin.Use(middleware.RequireAnyPermission(rbacReader, "blog.manager"))
	admin.GET("/stats/access/:day", gatewayHandler)
	admin.POST("/search/reindex", gatewayHandler)
}
