package logger

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	rabbitConn    *amqp.Connection
	rabbitChannel *amqp.Channel
	rabbitQueue   amqp.Queue
)

func InitRabbitMQ(url string) error {
	var err error

	rabbitConn, err = amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	rabbitChannel, err = rabbitConn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// deklarasi queue — otomatis membuat queue "gin-logs" di RabbitMQ UI
	rabbitQueue, err = rabbitChannel.QueueDeclare(
		"gin-logs", // nama queue, akan muncul di UI
		true,       // durable: queue tidak hilang saat RabbitMQ restart
		false,      // auto-delete
		false,      // exclusive
		false,      // no-wait
		amqp.Table{
			"x-message-ttl": int32(86400000), // pesan otomatis hapus setelah 24 jam
		},
	)

	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	return nil
}

func publishToRabbitMQ(body []byte) {
	if rabbitChannel == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second) // timeout untuk publish
	defer cancel()                                                          // defer cancel untuk memastikan context dibersihkan

	_ = rabbitChannel.PublishWithContext(ctx,
		"",               // exchange default
		rabbitQueue.Name, // routing key = nama queue
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent, // pesan tidak hilang saat RabbitMQ restart
			Body:         body,
		},
	)
}

func CloseRabbitMQ() { // pastikan channel dan koneksi ditutup saat aplikasi berhenti
	if rabbitChannel != nil {
		rabbitChannel.Close()
	}

	if rabbitConn != nil {
		rabbitConn.Close()
	}
}
