package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	paymentServiceURL := os.Getenv("PAYMENT_SERVICE_URL")

	target, err := url.Parse(paymentServiceURL)
	if err != nil {
		log.Fatalf("invalid payment service URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods("GET")

	// Route all /api/v1/* to payment service
	r.PathPrefix("/api/v1/payments").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip /api/v1 prefix before forwarding
		r.URL.Path = r.URL.Path[len("/api/v1"):]
		log.Printf("→ Forwarding %s %s", r.Method, r.URL.Path)
		proxy.ServeHTTP(w, r)
	})

	log.Println("API Gateway running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
