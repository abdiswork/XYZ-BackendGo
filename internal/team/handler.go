package team

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/xyzcorp/football-backend/internal/httpx"
	"github.com/xyzcorp/football-backend/internal/storage"
)

type Handler struct {
	service Service
	store   *storage.ImageStore
	baseURL string
}

func NewHandler(service Service, store *storage.ImageStore, baseURL string) *Handler {
	return &Handler{service: service, store: store, baseURL: baseURL}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	teams := rg.Group("/teams")
	teams.POST("", h.create)
	teams.GET("", h.list)
	teams.GET("/:id", h.get)
	teams.PUT("/:id", h.update)
	teams.DELETE("/:id", h.delete)
	teams.POST("/:id/logo", h.uploadLogo)
}

func (h *Handler) uploadLogo(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}

	fileHeader, err := c.FormFile("logo")
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, "logo file is required (form field 'logo')", nil)
		return
	}

	relPath, err := h.store.Save(fileHeader)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrTooLarge):
			httpx.Error(c, http.StatusRequestEntityTooLarge, "logo file too large", nil)
		case errors.Is(err, storage.ErrUnsupportedType):
			httpx.Error(c, http.StatusUnsupportedMediaType, "unsupported file type (allowed: png, jpeg, webp)", nil)
		default:
			httpx.HandleError(c, err)
		}
		return
	}

	t, err := h.service.UpdateLogo(c.Request.Context(), id, h.publicURL(c, relPath))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "logo uploaded", t)
}

func (h *Handler) publicURL(c *gin.Context, relPath string) string {
	if h.baseURL != "" {
		return strings.TrimRight(h.baseURL, "/") + relPath
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host + relPath
}

func (h *Handler) create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, err)
		return
	}
	t, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.Created(c, "team created", t)
}

func (h *Handler) list(c *gin.Context) {
	teams, err := h.service.List(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "teams retrieved", teams)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	t, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "team retrieved", t)
}

func (h *Handler) update(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, err)
		return
	}
	t, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "team updated", t)
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "team deleted", nil)
}
