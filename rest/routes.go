package rest

import (
	"github.com/gin-gonic/gin"
	"user-management/rest/handlers"
	"user-management/rest/middlewares"
)

func setupRoutes(r *gin.Engine, handler *handlers.Handler) {
	r.Use(middlewares.CORS())

	api := r.Group("/api/v1")
	{
		api.POST("/login", handler.Login)
		api.POST("/users", handler.CreateUser)

		protected := api.Group("/")
		protected.Use(middlewares.AuthMiddleware())
		{
			protected.GET("/users", handler.GetUsers)
			protected.GET("/users/:id", handler.GetUser)
			protected.PUT("/users/:id", handler.UpdateUser)
			protected.DELETE("/users/:id", handler.DeleteUser)
		}
	}
}