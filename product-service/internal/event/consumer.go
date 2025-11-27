package event

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func ConsumeOrders(queueName string, handler func(body []byte) error) {
	ch := GetChannel()

	q, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("❌ Failed to declare queue: %s", err)
	}

	msgs, err := ch.Consume(
		q.Name,
		"",    // consumer
		false, // autoAck
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("❌ Failed to consume messages: %s", err)
	}

	log.Println("👂 Waiting for order messages...")

	for msg := range msgs {
		go func(m amqp.Delivery) {
			if err := handler(m.Body); err != nil {
				log.Printf("⚠️ Error processing message: %s", err)
				m.Nack(false, true) // requeue
				return
			}
			m.Ack(false)
		}(msg)
	}
}
