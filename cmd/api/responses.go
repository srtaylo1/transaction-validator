package main

import (
	"encoding/json"
	"net/http"

	"github.com/srtaylo1/transaction-validator/internal/validator"
)

type SuccessResponse struct {
	Valid         bool   `json:"valid"`
	TransactionId string `json:"transaction_id"`
	Message       string `json:"message"`
}

type Error struct {
	Valid  bool                        `json:"valid"`
	Errors []validator.ValidationError `json:"errors"`
}

func SuccessfulResponse(responseWriter http.ResponseWriter, isValid bool, transactionId string) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(http.StatusOK)

	json.NewEncoder(responseWriter).Encode(&SuccessResponse{
		Valid:         isValid,
		TransactionId: transactionId,
		Message:       "Transaction is valid",
	})

}

func ErrorResponse(responseWriter http.ResponseWriter, isValid bool, errors []validator.ValidationError) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(http.StatusUnprocessableEntity)

	json.NewEncoder(responseWriter).Encode(&Error{
		Valid:  isValid,
		Errors: errors,
	})

}
