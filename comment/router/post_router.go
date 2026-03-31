package router

import (
	"comment/client"
	"comment/config"
	"comment/handler"
	"comment/repository"
	"comment/service"
	"fmt"

	"github.com/gin-gonic/gin"
)

func PostRouter(api *gin.RouterGroup) {
	CommentRepository := repository.NewCommentRepository(config.DB)
	CommentService := service.NewCommentService(CommentRepository)
	postClient := client.NewPostServiceClient(fmt.Sprintf("%s:%s", config.ENV.PostGRPCURL, config.ENV.PostGRPCAddr))
	CommentHandler := handler.NewCommentHandler(CommentService, postClient)

	post := api.Group("/comment")

	post.POST("/:id", CommentHandler.Create)
	post.GET("/:id", CommentHandler.GetComment)
}
