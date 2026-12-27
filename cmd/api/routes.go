package main

import "net/http"


func (app *Application)  getRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/transaction/validate/", ValidateTransaction)
	return mux
}