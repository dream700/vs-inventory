package main

import (
	"log"
	"net/http"
	"prototype/backend/api"
)

func main() {
	// Register the inventory handlers
	http.HandleFunc("/api/inventory", api.InventoryHandler)
	http.HandleFunc("/api/inventory/import", api.ImportHandler)
	http.HandleFunc("/api/inventory/load-example", api.LoadExampleHandler)

	// Serve static files from the frontend directory
	fs := http.FileServer(http.Dir("frontend/"))
	http.Handle("/", fs)

	// Start the server
	log.Println("Server starting on :8083")
	err := http.ListenAndServe(":8083", nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}