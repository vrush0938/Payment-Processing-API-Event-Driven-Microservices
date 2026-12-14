package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/segmentio/kafka-go"
)

type fakeStore struct {
	payments map[string]*Payment
}

func newFakeStore() *fakeStore { return &fakeStore{payments: map[string]*Payment{}} }

func (f *fakeStore) CreatePayment(_ context.Context, req CreatePaymentRequest) (*Payment, error) {
	p := &Payment{ID: "pay-1", UserID: req.UserID, Amount: req.Amount, Currency: req.Currency,
		Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	f.payments[p.ID] = p
	return p, nil
}

func (f *fakeStore) GetPayment(_ context.Context, id string) (*Payment, error) {
	return f.payments[id], nil
}

func (f *fakeStore) ListPayments(_ context.Context, userID string) ([]Payment, error) {
	var out []Payment
	for _, p := range f.payments {
		if p.UserID == userID {
			out = append(out, *p)
		}
	}
	return out, nil
}

type fakePublisher struct{ sent []kafka.Message }

func (f *fakePublisher) WriteMessages(_ context.Context, msgs ...kafka.Message) error {
	f.sent = append(f.sent, msgs...)
	return nil
}

func newTestRouter(store PaymentStore, pub EventPublisher) *mux.Router {
	h := NewHandler(store, pub)
	r := mux.NewRouter()
	r.HandleFunc("/payments", h.CreatePayment).Methods("POST")
	r.HandleFunc("/payments/{id}", h.GetPayment).Methods("GET")
	r.HandleFunc("/payments", h.ListPayments).Methods("GET")
	return r
}

func TestCreatePaymentStoresAndPublishes(t *testing.T) {
	store, pub := newFakeStore(), &fakePublisher{}
	body, _ := json.Marshal(CreatePaymentRequest{UserID: "user-1", Amount: 99.99, Currency: "EUR"})

	rr := httptest.NewRecorder()
	newTestRouter(store, pub).ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/payments", bytes.NewReader(body)))

	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusCreated)
	}
	if len(store.payments) != 1 {
		t.Fatalf("stored %d payments, want 1", len(store.payments))
	}
	if len(pub.sent) != 1 || string(pub.sent[0].Key) != "pay-1" {
		t.Fatalf("expected one event keyed by payment ID, got %+v", pub.sent)
	}
}

func TestCreatePaymentRejectsInvalidInput(t *testing.T) {
	cases := map[string]string{
		"negative amount":  `{"user_id":"u1","amount":-5,"currency":"EUR"}`,
		"missing currency": `{"user_id":"u1","amount":10}`,
		"missing user":     `{"amount":10,"currency":"EUR"}`,
		"not json":         `{`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			pub := &fakePublisher{}
			rr := httptest.NewRecorder()
			newTestRouter(newFakeStore(), pub).ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/payments", bytes.NewBufferString(body)))
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rr.Code)
			}
			if len(pub.sent) != 0 {
				t.Fatal("published an event for an invalid request")
			}
		})
	}
}

func TestGetPaymentNotFound(t *testing.T) {
	rr := httptest.NewRecorder()
	newTestRouter(newFakeStore(), &fakePublisher{}).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/payments/missing", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}
}

func TestListPaymentsNeedsUserID(t *testing.T) {
	rr := httptest.NewRecorder()
	newTestRouter(newFakeStore(), &fakePublisher{}).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/payments", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}
