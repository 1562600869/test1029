package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 5826, "server port")
	flag.Parse()

	db, err := InitDB("books_exchange.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	handler := NewHandler(db)
	mux := http.NewServeMux()
	handler.SetupRoutes(mux)

	fmt.Printf("Server starting on port %d...\n", *port)
	fmt.Printf("Visit http://localhost:%d\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
}
