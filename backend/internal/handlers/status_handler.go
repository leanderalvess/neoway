package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lvdalves/neoway-backend/internal/service"
)

var startTime time.Time

func init() {
	startTime = time.Now()
}

type StatusHandler struct{}

func NewStatusHandler() *StatusHandler {
	return &StatusHandler{}
}

// GetStatus godoc
// @Summary Status do sistema
// @Description Retorna informações sobre o status do sistema, uptime e contador de queries
// @Tags status
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /status [get]
func (h *StatusHandler) GetStatus(c *gin.Context) {
	uptime := time.Since(startTime)
	queryCount := service.GetQueryCount()

	c.JSON(http.StatusOK, gin.H{
		"status":       "ok",
		"uptime":       uptime.String(),
		"uptime_seconds": int64(uptime.Seconds()),
		"query_count":  queryCount,
		"timestamp":    time.Now().Format(time.RFC3339),
	})
}

func ResetStartTime() {
	startTime = time.Now()
	service.ResetQueryCounter()
}
