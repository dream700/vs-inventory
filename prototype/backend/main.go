package main

import (
	"log"
	"net/http"
	"prototype/backend/api"
)

func main() {
	// Serve static files from the frontend directory
	// This must be registered before API handlers to avoid conflicts
	fs := http.FileServer(http.Dir("../frontend/"))
	http.Handle("/", fs)

	// Register the inventory handlers
	http.HandleFunc("/api/inventory", api.InventoryHandler)
	http.HandleFunc("/api/inventory/import", api.ImportHandler)
	// Заменяем старые обработчики на унифицированный
	http.HandleFunc("/api/inventory/project", api.UnifiedProjectHandler)
	http.HandleFunc("/api/inventory/import-folder", api.ImportFolderHandler)
	http.HandleFunc("/api/inventory/load-example", api.LoadExampleHandler)
	http.HandleFunc("/api/inventory/variable", api.VariableHandler)

	// Start the server
	log.Println("Server starting on :8085")
	err := http.ListenAndServe(":8085", nil)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
