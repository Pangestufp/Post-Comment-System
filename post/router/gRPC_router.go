package router

import (
	"post/config"
	"post/handler"
	"post/repository"
	"post/service"

	"google.golang.org/grpc"
)

func GRPCRouter(grpcServer *grpc.Server) {
	postRepository := repository.NewTicketRepository(config.DB)
	postService := service.NewPostService(postRepository)
	handler.NewPostgRPCHandler(grpcServer, postService)
}
