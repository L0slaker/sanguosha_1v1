package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleWS 校验参数后把 HTTP 请求升级为 WebSocket 连接。
func (s *Server) handleWS(c *gin.Context) {
	roomID := c.Query("room_id")
	playerID := c.Query("player_id")
	if roomID == "" || playerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room_id and player_id are required"})
		return
	}

	if err := s.manager.Connect(c.Writer, c.Request, roomID, playerID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}
