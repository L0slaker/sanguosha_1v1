package service

import (
	"errors"
	"net/http"

	"sanguosha/internal/dao"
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

type MatchHistoryService struct {
	dao *dao.MatchDAO
}

func NewMatchHistoryService(matchDAO *dao.MatchDAO) *MatchHistoryService {
	return &MatchHistoryService{dao: matchDAO}
}

func (s *MatchHistoryService) ListMatches(limit int) ([]game.MatchSummary, error) {
	if s == nil || s.dao == nil {
		return nil, errors.New("match history not configured")
	}
	return s.dao.ListMatches(limit)
}

func (s *MatchHistoryService) ListMatchLogs(matchID int64) ([]game.MatchLog, error) {
	if s == nil || s.dao == nil {
		return nil, errors.New("match history not configured")
	}
	return s.dao.ListMatchLogs(matchID)
}
