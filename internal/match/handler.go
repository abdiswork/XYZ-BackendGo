package match

import (
	"github.com/gin-gonic/gin"

	"github.com/xyzcorp/football-backend/internal/httpx"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	matches := rg.Group("/matches")
	matches.POST("", h.create)
	matches.GET("", h.list)
	matches.GET("/:id", h.get)
	matches.PUT("/:id", h.update)
	matches.DELETE("/:id", h.delete)
	matches.POST("/:id/result", h.reportResult)
	matches.GET("/:id/report", h.report)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, err)
		return
	}
	m, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.Created(c, "match scheduled", m)
}

func (h *Handler) list(c *gin.Context) {
	matches, err := h.service.List(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "matches retrieved", matches)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	m, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "match retrieved", m)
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
	m, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "match updated", m)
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
	httpx.OK(c, "match deleted", nil)
}

func (h *Handler) reportResult(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	var req ReportResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, err)
		return
	}
	m, err := h.service.ReportResult(c.Request.Context(), id, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "match result reported", m)
}

func (h *Handler) report(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	report, err := h.service.Report(c.Request.Context(), id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "match report retrieved", report)
}
