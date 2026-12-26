package handler

import (
	"crypto/rsa"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ipuppet/aqua/server/pkg/apperr"
	"github.com/ipuppet/aqua/server/pkg/infra/cache"
	"github.com/ipuppet/aqua/server/pkg/rbac"
	"github.com/ipuppet/aqua/server/pkg/transport/middleware"
	"github.com/ipuppet/aqua/server/pkg/transport/response"
	"github.com/ipuppet/aqua/server/services/admin/internal/httpbind"
	"github.com/ipuppet/aqua/server/services/admin/logic"
)

// FileHandler exposes file upload/delete APIs.
type FileHandler struct {
	fileService *logic.FileService
	publicKey   *rsa.PublicKey
	rbacReader  rbac.Reader
	store       cache.Store
}

// NewFileHandler constructs the handler.
func NewFileHandler(fileService *logic.FileService, rbacReader rbac.Reader, publicKey *rsa.PublicKey, store cache.Store) *FileHandler {
	if fileService == nil {
		return nil
	}
	return &FileHandler{
		fileService: fileService,
		publicKey:   publicKey,
		rbacReader:  rbacReader,
		store:       store,
	}
}

// Register binds the file routes.
func (h *FileHandler) Register(e *gin.Engine) {
	if h == nil {
		return
	}
	r := e.Group("/v1/files")
	r.Use(middleware.Authenticate(h.publicKey, h.store))
	r.Use(middleware.RequireAnyPermission(h.rbacReader, "blog.manager"))
	r.GET("/images/:module", h.fsListImages)
	r.POST("/images/:module", h.fsUploadImage)
	r.DELETE("/images/*path", h.fsDeleteImage)
}

// FSRequestURI captures upload route params.
type FSRequestURI struct {
	Module string `uri:"module" binding:"required"`
}

// FSDeleteURI captures delete route params.
type FSDeleteURI struct {
	Path string `uri:"path" binding:"required"` // e.g. blog/2025-02-27/xxx.png
}

// 文件处理函数
func (h *FileHandler) fsUploadImage(c *gin.Context) {
	var uriParam FSRequestURI
	if !httpbind.BindURI(c, &uriParam) {
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		response.Fail(c, apperr.BadRequest("image is required"))
		return
	}

	src, err := file.Open()
	if err != nil {
		response.OKOrFail(c, err)
		return
	}
	defer func() { _ = src.Close() }()

	info, err := h.fileService.UploadImage(c.Request.Context(), uriParam.Module, file.Filename, src)
	response.OKWithDataOrFail(c, info, err)
}

func (h *FileHandler) fsDeleteImage(c *gin.Context) {
	var uriParam FSDeleteURI
	if !httpbind.BindURI(c, &uriParam) {
		return
	}
	path := strings.TrimPrefix(uriParam.Path, "/")
	if path == "" {
		response.Fail(c, apperr.BadRequest("path is required"))
		return
	}

	err := h.fileService.DeleteImage(c.Request.Context(), path)
	response.OKOrFail(c, err)
}

func (h *FileHandler) fsListImages(c *gin.Context) {
	var uriParam FSRequestURI
	if !httpbind.BindURI(c, &uriParam) {
		return
	}

	refresh := c.Query("refresh") == "true"
	images, err := h.fileService.ListImages(c.Request.Context(), uriParam.Module, refresh)
	response.OKWithDataOrFail(c, images, err)
}
