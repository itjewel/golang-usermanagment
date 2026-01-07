package rest

import (
	"github.com/gin-gonic/gin"
	"user-management/config"
	"user-management/rest/handlers"
	"user-management/user"
)

type Server struct {
	router  *gin.Engine
	handler *handlers.Handler
}

func NewServer(userSvc user.Service) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	handler := handlers.NewHandler(userSvc)

	server := &Server{
		router:  router,
		handler: handler,
	}

	setupRoutes(router, handler)
	return server
}

func (s *Server) Start() {
	port := config.AppConfig.Server.Port
	s.router.Run(":" + port)
}