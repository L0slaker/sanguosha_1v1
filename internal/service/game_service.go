package service

import (
	"net/http"

	"sanguosha/internal/game"
)

type GameService struct {
	manager *game.Manager
}

func NewGameService(store game.MatchStore) *GameService {
	return &GameService{manager: game.NewManager(store)}
}

func (s *GameService) CreateRoom() *game.Room {
	return s.manager.CreateRoom()
}

func (s *GameService) JoinRoom(roomID, name string) (*game.Player, *game.Room, error) {
	return s.manager.JoinRoom(roomID, name)
}

func (s *GameService) Connect(w http.ResponseWriter, r *http.Request, roomID, playerID string) error {
	return s.manager.Connect(w, r, roomID, playerID)
}

type HeroService struct{}

func NewHeroService() *HeroService {
	return &HeroService{}
}

func (s *HeroService) ListHeroes() []game.HeroProfile {
	return game.AllHeroProfiles()
}
