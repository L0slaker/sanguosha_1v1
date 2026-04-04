package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type createRoomResponse struct {
	RoomID string `json:"room_id"`
}

type joinRoomResponse struct {
	RoomID   string `json:"room_id"`
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
	HeroID   string `json:"hero_id"`
	Seat     int    `json:"seat"`
	Status   string `json:"status"`
}

// handleCreateRoom 创建内存房间，并把 room_id 返回给前端。
func (s *Server) handleCreateRoom(c *gin.Context) {
	room := s.manager.CreateRoom()
	c.JSON(http.StatusOK, createRoomResponse{RoomID: room.ID})
}

// handleJoinRoom 根据查询参数把玩家加入指定房间。
func (s *Server) handleJoinRoom(c *gin.Context) {
	roomID := c.Query("room_id")
	name := c.Query("name")
	heroID := c.Query("hero_id")
	if roomID == "" || name == "" || heroID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room_id, name, hero_id are required"})
		return
	}

	player, room, err := s.manager.JoinRoom(roomID, name, heroID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, joinRoomResponse{
		RoomID:   room.ID,
		PlayerID: player.ID,
		Name:     player.Name,
		HeroID:   player.HeroID,
		Seat:     player.Seat,
		Status:   room.Status,
	})
}
