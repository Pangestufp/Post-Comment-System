package client

import (
	"comment/post"
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PostServiceClient struct {
	client post.PostServiceClient
}

func NewPostServiceClient(addr string) *PostServiceClient {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	log.Printf("gRPC post-service client connected to %s", addr)

	return &PostServiceClient{
		client: post.NewPostServiceClient(conn),
	}
}

func (c *PostServiceClient) ValidatePost(postID string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.client.GetPost(ctx, &post.GetPostRequest{PostID: postID})
	if err != nil {
		log.Printf("gRPC ValidatePost error: %v", err)
		return false
	}

	if res.Status == 0 {
		log.Printf("gRPC ValidatePost: post %s not found", postID)
		return false
	}

	log.Printf("gRPC ValidatePost: post %s valid", postID)
	return true
}
