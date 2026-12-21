package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type StatusResponse struct {
	Status string `json:"status"`
}

func handlePayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(StatusResponse{Status: "success"})

	if err != nil {
		log.Printf("failed to write response: %v", err)
		return
	}

}

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("POST /payment", handlePayment)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
