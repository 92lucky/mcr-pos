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
    var err error

    // pakai env RABBITMQ_URL
    url := os.Getenv("RABBITMQ_URL")
    if url == "" {
        url = "amqp://guest:guest@rabbitmq:5672/" // DEFAULT DALAM DOCKER
    }

    log.Println("🔌 Connecting to RabbitMQ:", url)

    conn, err = amqp.Dial(url)
    if err != nil {
        log.Fatalf("❌ Failed to connect RabbitMQ: %v", err)
    }

    channel, err = conn.Channel()
    if err != nil {
        log.Fatalf("❌ Failed to open RabbitMQ channel: %v", err)
    }

    log.Println("✅ RabbitMQ connection READY")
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
    log.Println("🔌 RabbitMQ connection CLOSED")
}
