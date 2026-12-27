package main

import (
	"net/http"
	"fmt"
)

func (app *Application) GetRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func (w http.ResponseWriter, r *http.Request){
		fmt.Fprintln(w, "Welcome to Transaction Validator API...")
	})
	mux.HandleFunc("POST /api/v1/transaction/validate/", ValidateTransaction)
	return mux
}
