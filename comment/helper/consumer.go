package helper

import (
	"comment/config"
	"encoding/json"
	"log"
)

type UserUpdatedEvent struct {
	Event   string `json:"event"`
	UserID  string `json:"user_id"`
	NewName string `json:"new_name"`
}

func ConsumeUserUpdated(queueName string, handler func(UserUpdatedEvent)) {
	ch, _ := config.RabbitConn.Channel()

	ch.ExchangeDeclare("user_events", "fanout", true, false, false, false, nil)

	q, _ := ch.QueueDeclare(
		queueName,
		true,
		false, false, false, nil,
	)

	ch.QueueBind(q.Name, "", "user_events", false, nil)

	msgs, _ := ch.Consume(q.Name, "", false, false, false, false, nil)

	log.Printf("Consumer [%s] listening...", queueName)

	go func() {
		for d := range msgs {
			var event UserUpdatedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				d.Nack(false, false)
				continue
			}
			handler(event)
			d.Ack(false)
		}
	}()
}
