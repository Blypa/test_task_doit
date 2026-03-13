package handlers

import (
	"net/http"

	"github.com/amazinum/test_task_doit/internal/models"
	"github.com/amazinum/test_task_doit/internal/services"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	travel *services.TravelService
}

func NewChatHandler(travel *services.TravelService) *ChatHandler {
	return &ChatHandler{travel: travel}
}

func (h *ChatHandler) Handle(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reply, err := h.travel.GetRecommendations(c.Request.Context(), req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.ChatResponse{Reply: reply})
}
