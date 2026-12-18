package handler

import (
	"crypto/rsa"

	"github.com/gin-gonic/gin"

	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/transport/middleware"
	"github.com/ipuppet/aqua/server/pkg/transport/response"
	"github.com/ipuppet/aqua/server/services/admin/dao"
)

// CacheHandler exposes cache management endpoints.
type CacheHandler struct {
	cacheService dao.CacheRepository
	publicKey    *rsa.PublicKey
	store        cache.Store
}

// NewCacheHandler constructs a CacheHandler.
func NewCacheHandler(cacheService dao.CacheRepository, publicKey *rsa.PublicKey, store cache.Store) *CacheHandler {
	return &CacheHandler{
		cacheService: cacheService,
		publicKey:    publicKey,
		store:        store,
	}
}

// Register wires cache routes.
func (h *CacheHandler) Register(e *gin.Engine) {
	if h == nil {
		return
	}
	r := e.Group("/api")
	r.Use(middleware.Authenticate(h.publicKey, h.store))
	r.DELETE("/cache", func(gc *gin.Context) {
		err := h.cacheService.Flush(gc.Request.Context())
		response.OKOrFail(gc, err)
	})
}
