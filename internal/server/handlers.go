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

func (s *Server) handleCreateRoom(c *gin.Context) {
	room := s.gameService.CreateRoom()
	c.JSON(http.StatusOK, createRoomResponse{RoomID: room.ID})
}

func (s *Server) handleJoinRoom(c *gin.Context) {
	roomID := c.Query("room_id")
	name := c.Query("name")
	if roomID == "" || name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room_id and name are required"})
		return
	}

	player, room, err := s.gameService.JoinRoom(roomID, name)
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

func (s *Server) handleListHeroes(c *gin.Context) {
	c.JSON(http.StatusOK, s.heroService.ListHeroes())
}
