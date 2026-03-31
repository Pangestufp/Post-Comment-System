package router

import (
	"post/config"
	"post/handler"
	"post/repository"
	"post/service"

	"github.com/gin-gonic/gin"
)

func PostRouter(api *gin.RouterGroup) {
	PostRepository := repository.NewTicketRepository(config.DB)
	PostService := service.NewPostService(PostRepository)
	PostHandler := handler.NewPostHandler(PostService)

	post := api.Group("/post")

	post.POST("", PostHandler.Create)
	post.GET("/:id", PostHandler.GetPost)
}
