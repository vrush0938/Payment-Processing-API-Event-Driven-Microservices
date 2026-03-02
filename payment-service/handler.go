package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/segmentio/kafka-go"
	shared "github.com/vrashabh/payment-api/shared"
)

type Handler struct {
	repo   *Repository
	writer *kafka.Writer
}

func NewHandler(repo *Repository, writer *kafka.Writer) *Handler {
	return &Handler{repo: repo, writer: writer}
}

func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var req CreatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 || req.Currency == "" || req.UserID == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	payment, err := h.repo.CreatePayment(ctx, req)
	if err != nil {
		log.Printf("ERROR creating payment: %v", err)
		http.Error(w, "failed to create payment", http.StatusInternalServerError)
		return
	}

	// Publish to Kafka
	event := shared.PaymentEvent{
		PaymentID: payment.ID,
		UserID:    payment.UserID,
		Amount:    payment.Amount,
		Currency:  payment.Currency,
		Status:    shared.StatusPending,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	h.publishEvent(ctx, event)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(PaymentResponse{Payment: payment, Message: "payment created"})
}

func (h *Handler) GetPayment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	payment, err := h.repo.GetPayment(r.Context(), id)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if payment == nil {
		http.Error(w, "payment not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payment)
}

func (h *Handler) ListPayments(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id query param required", http.StatusBadRequest)
		return
	}

	payments, err := h.repo.ListPayments(r.Context(), userID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payments)
}

func (h *Handler) publishEvent(ctx context.Context, event shared.PaymentEvent) {
	data, _ := json.Marshal(event)
	err := h.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.PaymentID),
		Value: data,
	})
	if err != nil {
		log.Printf("WARN failed to publish kafka event: %v", err)
	}
}