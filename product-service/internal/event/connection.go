package event

import (
	"log"
	"os"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	conn    *amqp.Connection
	channel *amqp.Channel
	once    sync.Once
)

func InitConnection() {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@rabbitmq:5672/" // fallback
	}
	
	
	

	var err error
	conn, err = amqp.Dial(url)
	if err != nil {
		log.Fatalf("❌ Failed to connect RabbitMQ: %s", err)
	}

	channel, err = conn.Channel()
	if err != nil {
		log.Fatalf("❌ Failed to open channel: %s", err)
	}

	log.Println("✅ RabbitMQ connection ready (Product Service)")
}

func GetChannel() *amqp.Channel {
	once.Do(InitConnection)
	return channel
}

func Close() {
	if channel != nil {
		channel.Close()
	}
	if conn != nil {
		conn.Close()
	}
	log.Println("✅ RabbitMQ connection closed (Product Service)")
}
