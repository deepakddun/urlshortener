// HTTP API entrypoint for the URL shortener service.

// This file belongs to the 'main' package so it can define the program entrypoint.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"urlshortener/internal/config"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintln(w, "ok")

}

func helloHandler(w http.ResponseWriter, r *http.Request) {

	var p Person

	fmt.Println("Inside the handler", r.URL.Path)

	body, _ := io.ReadAll(r.Body)
	fmt.Println(string(body))

	r.Body = io.NopCloser(bytes.NewBuffer(body)) // restore body
	json.NewDecoder(r.Body).Decode(&p)

	fmt.Println(p.Name)
	fmt.Fprintln(w, "OK")
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	//fmt.Println("Inside the handler", r.URL.Path)
}

func main() {
	// http.HandleFunc("/", helloHandler)
	// http.HandleFunc("/favicon.ico", faviconHandler)
	// http.HandleFunc("/health", healthHandler)

	// srv := &http.Server{
	// 	Addr:              ":8080",
	// 	Handler:           nil,
	// 	ReadTimeout:       5 * time.Second,
	// 	WriteTimeout:      10 * time.Second,
	// 	IdleTimeout:       60 * time.Second,
	// 	ReadHeaderTimeout: 2 * time.Second,
	// }

	// fmt.Println("Server running on :8080")
	// srv.ListenAndServe()

	// main is the entrypoint: it wires config, logger, DB, services, HTTP server, and handles graceful shutdown.

	// 1. Load configuration
	cfg, err := config.LoadConfig("internal/config/config.yml")
	if err != nil {
		log.Fatal(err)
	}
	// 2. Initialize logger
	logger := log.New(os.Stdout, cfg.AppEnv, log.LstdFlags)

	logger.Printf("Application is starting for %s", cfg.AppEnv)

	// 3. Connect to database

	// 4. Initialize storage layer

	// 5. Initialize shortener service

	// 6. Build HTTP router

	// 7. Configure HTTP server

	// 8. Start server in a goroutine

	// 9. Wait for shutdown signal

	// 10. Perform graceful shutdown

}
