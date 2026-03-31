package helper

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

type UserUpdatedEvent struct {
	Event   string `json:"event"`
	UserID  string `json:"user_id"`
	NewName string `json:"new_name"`
}

func PublishUserUpdated(conn *amqp.Connection, userID, newName string) error {
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	err = ch.ExchangeDeclare(
		"user_events",
		"fanout",
		true,
		false, false, false, nil,
	)
	if err != nil {
		return err
	}

	payload := UserUpdatedEvent{
		Event:   "user.name.updated",
		UserID:  userID,
		NewName: newName,
	}
	body, _ := json.Marshal(payload)

	return ch.PublishWithContext(
		context.Background(),
		"user_events",
		"",
		false, false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
