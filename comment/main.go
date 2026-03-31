package main

import (
	"comment/config"
	"comment/consumer"
	"comment/router"
	"fmt"
	"log"
	"net/http"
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

	consumer.StartConsumers(config.DB)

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
