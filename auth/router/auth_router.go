package router

import (
	"auth/config"
	"auth/handler"
	"auth/repository"
	"auth/service"

	"github.com/gin-gonic/gin"
)

func AuthRouter(api *gin.RouterGroup) {
	AuthRepository := repository.NewAuthRepository(config.DB)
	AuthService := service.NewAuthService(AuthRepository, config.RedisClient, config.RabbitConn)
	AuthHandler := handler.NewAuthHandler(AuthService)

	api.POST("/register", AuthHandler.Register)
	api.POST("/login", AuthHandler.Login)
	api.PATCH("/user", AuthHandler.UpdateName)
	api.GET("/user/:id", AuthHandler.GetByID)
}
