package universities

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.ListUniversities(c.Request.Context())
	if err != nil {
		slog.Error("failed to list active universities", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to retrieve universities",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"universities": items,
	})
}

func (h *Handler) ListDepartments(c *gin.Context) {
	items, err := h.service.ListDepartments(
		c.Request.Context(),
		c.Param("id"),
	)
	if err != nil {
		if errors.Is(err, ErrInvalidUniversityID) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid university ID",
			})
			return
		}

		slog.Error("failed to list university departments", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to retrieve departments",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"departments": items,
	})
}
