package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/mehmetalitilgen/posmock/internal/server"
)

// type StatusResponse struct {
// 	Status string `json:"status"`
// }

type PaymentCard struct {
	CardHolderName string `json:"cardHolderName"`
	CardNumber     string `json:"cardNumber"`
	ExpireMonth    string `json:"expireMonth"`
	ExpireYear     string `json:"expireYear"`
	Cvc            string `json:"cvc"`
}

type PaymentRequest struct {
	Price          string      `json:"price"`
	Currency       string      `json:"currency"`
	ConversationID string      `json:"conversationId"`
	PaymentCard    PaymentCard `json:"paymentCard"`
}

func handlePayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req PaymentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	log.Println("conservation id: ", req.ConversationID)

}

var (
	ErrInvalidPrice    = errors.New("Invalid Price Error")
	ErrInvalidCurrency = errors.New("Invalid Currency Error")
	ErrMissingCard     = errors.New("Invalid Card Error")
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("POST /payment", handlePayment)

	handler := server.RequestID(server.Logging(server.Recoverer(mux)))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
