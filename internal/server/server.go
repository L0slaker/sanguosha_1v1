package server

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"sanguosha/internal/game"
)

type Server struct {
	engine  *gin.Engine
	manager *game.Manager
}

// NewServer 初始化 Gin、房间管理器和全部路由。
func NewServer() *Server {
	manager := game.NewManager()
	engine := gin.Default()

	s := &Server{
		engine:  engine,
		manager: manager,
	}
	s.registerRoutes()
	return s
}

// Run 启动 HTTP 服务。
func (s *Server) Run(addr string) error {
	return s.engine.Run(addr)
}

// registerRoutes 注册静态文件、页面入口和 API。
func (s *Server) registerRoutes() {
	s.engine.Static("/static", filepath.Join("web", "static"))
	s.engine.GET("/", func(c *gin.Context) {
		c.File(filepath.Join("web", "static", "index_vue_v2.html"))
	})

	s.engine.POST("/room/create", s.handleCreateRoom)
	s.engine.POST("/room/join", s.handleJoinRoom)
	s.engine.GET("/ws", s.handleWS)
	s.engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
}
