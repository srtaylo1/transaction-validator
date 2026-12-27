package main

import (
	"fmt"
	"net/http"
)

func ValidateTransaction(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
	fmt.Println("Method Not Implemented...")
}
