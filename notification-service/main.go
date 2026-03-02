package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/segmentio/kafka-go"
	shared "github.com/vrashabh/payment-api/shared"
)

func main() {
	kafkaBroker := os.Getenv("KAFKA_BROKER")

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{kafkaBroker},
		Topic:   shared.TopicPaymentEvents,
		GroupID: "notification-service",
	})
	defer reader.Close()

	log.Println("Notification service listening for payment events...")

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("ERROR reading kafka message: %v", err)
			continue
		}

		var event shared.PaymentEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("ERROR parsing event: %v", err)
			continue
		}

		// In production: send email/SMS/webhook here
		log.Printf("📨 NOTIFICATION → Payment %s for user %s: %.2f %s [%s]",
			event.PaymentID, event.UserID, event.Amount, event.Currency, event.Status)
	}
}