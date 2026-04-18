package server

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"sanguosha/internal/dao"
	"sanguosha/internal/game"
	"sanguosha/internal/service"
)

type Server struct {
	engine       *gin.Engine
	gameService  *service.GameService
	heroService  *service.HeroService
	matchService *service.MatchHistoryService
}

func NewServer(cfg Config) (*Server, error) {
	db, err := cfg.OpenDB()
	if err != nil {
		return nil, err
	}
	if err := LoadHeroesIntoMemory(db); err != nil {
		return nil, err
	}

	matchDAO, err := dao.NewMatchDAO(db)
	if err != nil {
		return nil, err
	}

	engine := gin.Default()
	s := &Server{
		engine:       engine,
		gameService:  service.NewGameService(matchDAO),
		heroService:  service.NewHeroService(),
		matchService: service.NewMatchHistoryService(matchDAO),
	}
	s.registerRoutes()
	return s, nil
}

func (s *Server) Run(addr string) error {
	return s.engine.Run(addr)
}

func (s *Server) registerRoutes() {
	s.engine.Static("/static", filepath.Join("web", "static"))
	s.engine.GET("/", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "portal.html"))
	})
	s.engine.GET("/lobby", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "lobby.html"))
	})
	s.engine.GET("/game", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "index_vue_v3.html"))
	})
	s.engine.GET("/user", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "user.html"))
	})
	s.engine.GET("/heroes-page", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "heroes.html"))
	})
	s.engine.GET("/matches-page", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "matches.html"))
	})

	s.engine.GET("/heroes", s.handleListHeroes)
	s.engine.GET("/matches", s.handleListMatches)
	s.engine.GET("/matches/:id/logs", s.handleMatchLogs)
	s.engine.POST("/room/create", s.handleCreateRoom)
	s.engine.POST("/room/join", s.handleJoinRoom)
	s.engine.GET("/ws", s.handleWS)
	s.engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
}

var _ game.MatchStore = (*dao.MatchDAO)(nil)
