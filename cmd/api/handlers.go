package main

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"

	"github.com/srtaylo1/transaction-validator/internal/transaction"
)

func ValidateTransaction(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	var transactionRequest transaction.Transaction
	err = json.NewDecoder(r.Body).Decode(&transactionRequest)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(w, "Unable to deserialize the request")
		return
	}

	err = json.NewEncoder(w).Encode(transactionRequest)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Unable to respond")
		return
	}

}
