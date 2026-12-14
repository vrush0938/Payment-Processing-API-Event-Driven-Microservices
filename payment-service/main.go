package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/segmentio/kafka-go"
	shared "github.com/vrush0938/Payment-api/shared"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	kafkaBroker := os.Getenv("KAFKA_BROKER")

	repo, err := NewRepository(dbURL)
	if err != nil {
		log.Fatalf("failed to init repository: %v", err)
	}

	writer := &kafka.Writer{
		Addr:                   kafka.TCP(kafkaBroker),
		Topic:                  shared.TopicPaymentEvents,
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}
	defer writer.Close()

	h := NewHandler(repo, writer)

	r := mux.NewRouter()
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")
	r.HandleFunc("/payments", h.CreatePayment).Methods("POST")
	r.HandleFunc("/payments/{id}", h.GetPayment).Methods("GET")
	r.HandleFunc("/payments", h.ListPayments).Methods("GET")

	log.Println("Payment service running on :8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}
