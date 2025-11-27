package event

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Publish sends a message to a queue
func Publish(queueName string, body []byte) error {
	ch := GetChannel()
	if ch == nil {
		log.Println("❌ Channel belum siap, skip publish")
		return nil
	}

	q, err := ch.QueueDeclare(
		queueName,
		true,  false, false, false, nil,
	)
	if err != nil {
		log.Println("❌ Failed to declare queue:", err)
		return err
	}

	err = ch.Publish(
		"", q.Name, false, false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		log.Println("❌ Failed to publish message:", err)
		return err
	}

	log.Println("✅ Published message to queue:", queueName)
	return nil
}
