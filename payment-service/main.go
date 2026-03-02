package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/segmentio/kafka-go"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	kafkaBroker := os.Getenv("KAFKA_BROKER")

	repo, err := NewRepository(dbURL)
	if err != nil {
		log.Fatalf("failed to init repository: %v", err)
	}

	writer := &kafka.Writer{
		Addr:     kafka.TCP(kafkaBroker),
		Topic:    "payment.events",
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	h := NewHandler(repo, writer)

	r := mux.NewRouter()
	r.HandleFunc("/payments", h.CreatePayment).Methods("POST")
	r.HandleFunc("/payments/{id}", h.GetPayment).Methods("GET")
	r.HandleFunc("/payments", h.ListPayments).Methods("GET")

	log.Println("Payment service running on :8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}
```

---

## 📄 `payment-service/go.mod`
```
module github.com/vrashabh/payment-api/payment-service

go 1.21

require (
    github.com/google/uuid v1.4.0
    github.com/gorilla/mux v1.8.1
    github.com/lib/pq v1.10.9
    github.com/segmentio/kafka-go v0.4.47
    github.com/vrashabh/payment-api/shared v0.0.0
)

replace github.com/vrashabh/payment-api/shared => ../shared