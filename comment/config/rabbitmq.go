package config

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

var RabbitConn *amqp.Connection

func ConnectRabbitMQ() {
	url := fmt.Sprintf("amqp://%s:%s@%s:%s/",
		ENV.RabbitMQUser,
		ENV.RabbitMQPass,
		ENV.RabbitMQHost,
		ENV.RabbitMQPort,
	)

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect RabbitMQ: %v", err)
	}
	RabbitConn = conn
	log.Println("RabbitMQ connected!")
}
