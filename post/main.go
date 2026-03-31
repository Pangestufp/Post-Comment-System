package main

import (
	"fmt"
	"log"
	"net/http"
	"post/config"
	"post/consumer"
	"post/router"
	"post/server"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()

	config.LoadDB()

	config.ConnectRabbitMQ()

	r := gin.Default()

	api := r.Group("/api")

	router.PostRouter(api)

	grpcSrv := server.NewGRPCServer(fmt.Sprintf(":%v", config.ENV.GRPCPort))

	consumer.StartConsumers(config.DB)

	go func() {
		if err := grpcSrv.Run(); err != nil {
			log.Fatal("gRPC server error:", err)
		}
	}()

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%v", config.ENV.Port),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
