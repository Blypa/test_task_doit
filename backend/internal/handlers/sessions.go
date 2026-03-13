package handlers

import (
	"net/http"

	"github.com/amazinum/test_task_doit/internal/storage"
	"github.com/gin-gonic/gin"
)

type SessionsHandler struct {
	store *storage.Store
}

func NewSessionsHandler(store *storage.Store) *SessionsHandler {
	return &SessionsHandler{store: store}
}

func (h *SessionsHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.GetAll())
}

func (h *SessionsHandler) Get(c *gin.Context) {
	id := c.Param("id")
	session, ok := h.store.GetByID(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}
	c.JSON(http.StatusOK, session)
}
