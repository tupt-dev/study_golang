package handlers

import (
	"ec_backend/internal/handlers/dto"
	"ec_backend/internal/repository"
	"ec_backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	router := gin.Default()
	userRepo := repository.NewUserRepository()

	userService := services.NewUserService(userRepo)

	authHandler := &AuthHandler{
		service: services.NewAuthService(),
	}

	userHandler := NewUserHandler(userService)

	public := router.Group("/api/v1")
	{
		public.POST("/login", authHandler.Login)
		public.POST("/user/register", userHandler.Register)
		// public.POST("/register", authHandler.Register)
	}

	// userRoutes := router.Group("/api/v1/user")

	// userRoutes.Use(middleware.AuthMiddleware())
	// {
	// 	userRoutes.GET("/profile", userHandler.GetProfile)
	// 	userRoutes.PUT("/profile", userHandler.UpdateProfile)
	// }

	router.NoRoute(func(c *gin.Context) {
		var response dto.ResponseDTO
		response.Message = "The requested resource was not found."
		c.JSON(http.StatusNotFound, response)
	})

	return router
}
