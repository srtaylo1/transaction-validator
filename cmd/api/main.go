package main

import (
	"log"
	"net/http"
	"time"
)

type Application struct {
}

func main() {

	app := Application{}
	server := &http.Server{
		Addr:         "8080",
		Handler:      app.getRoutes(),
		ReadTimeout:  5 * time.Second,
		IdleTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Fatal(server.ListenAndServe(), "Starting to listen on port 8080...")
}
