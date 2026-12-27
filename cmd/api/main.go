package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

type Application struct {
	config string
}

func main() {

	app := &Application{}
	server := &http.Server{
		Addr:         ":8080",
		Handler:      app.GetRoutes(),
		ReadTimeout:  5 * time.Second,
		IdleTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	err := server.ListenAndServe()

	if err != nil{
		log.Fatal(err)
	}

	fmt.Printf("Listening to server on port: %s", server.Addr)
}
