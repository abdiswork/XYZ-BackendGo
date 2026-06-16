package player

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
	players := rg.Group("/players")
	players.POST("", h.create)
	players.GET("", h.list)
	players.GET("/:id", h.get)
	players.PUT("/:id", h.update)
	players.DELETE("/:id", h.delete)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(c, err)
		return
	}
	p, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.Created(c, "player created", p)
}

func (h *Handler) list(c *gin.Context) {
	var teamID *int64
	if id, ok, err := httpx.QueryInt64(c, "team_id"); err != nil {
		httpx.Error(c, 400, "invalid team_id", nil)
		return
	} else if ok {
		teamID = &id
	}
	players, err := h.service.List(c.Request.Context(), teamID)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "players retrieved", players)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := httpx.IDParam(c, "id")
	if !ok {
		return
	}
	p, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "player retrieved", p)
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
	p, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, "player updated", p)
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
	httpx.OK(c, "player deleted", nil)
}
