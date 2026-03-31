package handler

import (
	"context"
	"log"
	"post/genproto/post"
	"post/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type postgRPCHandler struct {
	service service.PostService
	post.UnimplementedPostServiceServer
}

func NewPostgRPCHandler(grpcServer *grpc.Server, s service.PostService) *postgRPCHandler {
	postgRPCHandler := &postgRPCHandler{
		service: s,
	}

	post.RegisterPostServiceServer(grpcServer, postgRPCHandler)

	return postgRPCHandler

}

func (h *postgRPCHandler) GetPost(ctx context.Context, req *post.GetPostRequest) (*post.GetPostResponse, error) {

	data, err := h.service.GetPostByID(req.GetPostID())

	log.Printf("gRPC GetPost called with postID: %s", req.GetPostID())

	if err != nil && data == nil {
		return nil, status.Errorf(codes.NotFound, "post not found: %v", err)
	}

	res := &post.GetPostResponse{
		Status: 1,
		PostID: data.ID,
	}

	return res, nil
}
