package main

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"

	"github.com/srtaylo1/transaction-validator/internal/transaction"
	"github.com/srtaylo1/transaction-validator/internal/validator"
)

func ValidateTransaction(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "	Unsupported content type", http.StatusUnsupportedMediaType)
		return
	}
	var transactionRequest transaction.Transaction
	err = json.NewDecoder(r.Body).Decode(&transactionRequest)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(w, "Unable to deserialize the request")
		return
	}

	if isValid, errs := validator.Validate(transactionRequest); errs != nil {
		ErrorResponse(w, isValid, errs)
	} else {
		SuccessfulResponse(w, isValid, transactionRequest.TransactionId)
	}

}
