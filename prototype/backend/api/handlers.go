package api

import (
	"encoding/json"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"prototype/backend/models"
	"prototype/backend/parser"
)

// Global variable to store ansible configuration
var ansibleConfig *parser.AnsibleConfig

// InventoryHandler handles requests for the inventory endpoint
func InventoryHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		handleGetInventory(w, r)
	case "POST":
		handlePostInventory(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
}

// handleGetInventory handles GET requests for inventory
func handleGetInventory(w http.ResponseWriter, r *http.Request) {
	// Always return empty inventory by default
	emptyInventory := map[string]interface{}{
		"all": map[string]interface{}{
			"name":     "all",
			"children": map[string]interface{}{},
			"hosts":    map[string]interface{}{},
			"vars":     map[string]interface{}{},
		},
	}
	
	jsonData, err := json.Marshal(emptyInventory)
	if err != nil {
		log.Printf("Failed to marshal empty inventory: %v", err)
		http.Error(w, "Failed to marshal empty inventory: "+err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// handlePostInventory handles POST requests to update inventory
func handlePostInventory(w http.ResponseWriter, r *http.Request) {
	// Read the request body
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		http.Error(w, "Failed to read request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Parse the inventory from the request body
	inventory, err := parser.ParseInventory(body)
	if err != nil {
		log.Printf("Failed to parse inventory: %v", err)
		http.Error(w, "Failed to parse inventory: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Save the inventory to file
	// Create directory if it doesn't exist
	if err := os.MkdirAll("test-data", 0755); err != nil {
		log.Printf("Failed to create test-data directory: %v", err)
		http.Error(w, "Failed to create test-data directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = ioutil.WriteFile("test-data/inventory.yml", body, 0644)
	if err != nil {
		log.Printf("Failed to save inventory: %v", err)
		http.Error(w, "Failed to save inventory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Inventory updated successfully",
		"data":    inventory,
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		http.Error(w, "Failed to marshal response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// detectFileType attempts to determine the type of file based on content and filename
func detectFileType(filename string, content []byte) string {
	// Check if it's ansible.cfg by filename
	if filename == "ansible.cfg" {
		return "ansible_cfg"
	}
	
	// Try to parse as YAML inventory
	var inventoryData map[string]interface{}
	if err := yaml.Unmarshal(content, &inventoryData); err == nil {
		// Check if it has inventory structure (contains 'all' or groups)
		if _, hasAll := inventoryData["all"]; hasAll {
			return "inventory_yaml"
		}
		// It's valid YAML but not inventory - treat as variables
		return "variables_yaml"
	}
	
	// Not valid YAML
	return "unknown"
}

// ImportHandler handles inventory import requests
func ImportHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only allow POST requests
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form with max memory of 10MB
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Printf("Failed to parse multipart form: %v", err)
		http.Error(w, "Failed to parse multipart form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get the file from the form
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		log.Printf("Failed to get file from form: %v", err)
		http.Error(w, "Failed to get file from form: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read the file content
	fileBytes, err := ioutil.ReadAll(file)
	if err != nil {
		log.Printf("Failed to read file: %v", err)
		http.Error(w, "Failed to read file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Detect file type
	fileType := detectFileType(fileHeader.Filename, fileBytes)
	
	var response map[string]interface{}
	var statusCode int

	switch fileType {
	case "inventory_yaml":
		// Parse as YAML inventory
		inventory, err := parser.ParseInventory(fileBytes)
		if err != nil {
			log.Printf("Failed to parse inventory: %v", err)
			response = map[string]interface{}{
				"success": false,
				"message": "Failed to parse inventory file",
				"error":   err.Error(),
				"filename": fileHeader.Filename,
				"file_type": "inventory_yaml",
			}
			statusCode = http.StatusBadRequest
			break
		}

		// Save the inventory to file
		if err := os.MkdirAll("test-data", 0755); err != nil {
			log.Printf("Failed to create test-data directory: %v", err)
			http.Error(w, "Failed to create test-data directory: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err = ioutil.WriteFile("test-data/inventory.yml", fileBytes, 0644)
		if err != nil {
			log.Printf("Failed to save inventory: %v", err)
			http.Error(w, "Failed to save inventory: "+err.Error(), http.StatusInternalServerError)
			return
		}

		response = map[string]interface{}{
			"success": true,
			"message": "Inventory imported successfully",
			"data":    inventory,
			"filename": fileHeader.Filename,
			"file_type": "inventory_yaml",
		}
		statusCode = http.StatusOK

	case "ansible_cfg":
		// Parse ansible.cfg
		config, err := parser.ParseAnsibleConfig(fileBytes)
		if err != nil {
			log.Printf("Failed to parse ansible.cfg: %v", err)
			response = map[string]interface{}{
				"success": false,
				"message": "Failed to parse ansible.cfg file",
				"error":   err.Error(),
				"filename": fileHeader.Filename,
				"file_type": "ansible_cfg",
			}
			statusCode = http.StatusBadRequest
			break
		}

		// Store the configuration globally
		ansibleConfig = config
		
		// Try to automatically load inventory from the path specified in ansible.cfg
		var inventory *models.Inventory
		var inventoryLoaded bool
		
		if config.InventoryPath != "" {
			// Handle relative paths - clean up the path
			inventoryPath := config.InventoryPath
			if !filepath.IsAbs(inventoryPath) {
				// Clean the path to handle "./" and other relative path components
				inventoryPath = filepath.Clean(inventoryPath)
			}
			
			// Try to read the inventory file
			if inventoryData, err := ioutil.ReadFile(inventoryPath); err == nil {
				// Get the directory containing the inventory file for loading group_vars/host_vars
				inventoryDir := filepath.Dir(inventoryPath)
				inventory, err = parser.ParseInventoryWithBasePath(inventoryData, inventoryDir)
				if err == nil {
					inventoryLoaded = true
					log.Printf("Successfully loaded inventory from: %s", inventoryPath)
					
					// Save the inventory to our test-data directory
					if err := os.MkdirAll("test-data", 0755); err == nil {
						ioutil.WriteFile("test-data/inventory.yml", inventoryData, 0644)
					}
				} else {
					log.Printf("Failed to parse inventory from %s: %v", inventoryPath, err)
				}
			} else {
				log.Printf("Failed to read inventory file %s: %v", inventoryPath, err)
			}
		}

		responseData := map[string]interface{}{
			"config": config,
			"inventory_loaded": inventoryLoaded,
		}
		
		if inventoryLoaded {
			responseData["inventory"] = inventory
		}

		message := "Ansible configuration loaded successfully"
		if inventoryLoaded {
			message += " and inventory loaded automatically"
		}
		
		response = map[string]interface{}{
			"success": true,
			"message": message,
			"data":    responseData,
			"filename": fileHeader.Filename,
			"file_type": "ansible_cfg",
		}
		statusCode = http.StatusOK

	case "variables_yaml":
		response = map[string]interface{}{
			"success": false,
			"message": "File is not a valid Ansible inventory. It appears to be a variables file.",
			"error":   "Invalid inventory structure",
			"filename": fileHeader.Filename,
			"file_type": "variables_yaml",
		}
		statusCode = http.StatusBadRequest

	default:
		response = map[string]interface{}{
			"success": false,
			"message": "File format not supported or invalid",
			"error":   "Unsupported file type",
			"filename": fileHeader.Filename,
			"file_type": "unknown",
		}
		statusCode = http.StatusBadRequest
	}

	// Send response
	jsonData, err := json.Marshal(response)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		http.Error(w, "Failed to marshal response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(statusCode)
	w.Write(jsonData)
}

// LoadExampleHandler handles loading example inventory from the example directory
func LoadExampleHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only allow GET requests
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Try to load ansible.cfg from example directory
	ansibleCfgPath := "../example/ansible-kube/ansible.cfg"
	configData, err := ioutil.ReadFile(ansibleCfgPath)
	if err != nil {
		log.Printf("Failed to read ansible.cfg from example: %v", err)
		response := map[string]interface{}{
			"success": false,
			"message": "Failed to read example ansible.cfg",
			"error":   err.Error(),
		}
		jsonData, _ := json.Marshal(response)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}

	config, err := parser.ParseAnsibleConfig(configData)
	if err != nil {
		log.Printf("Failed to parse ansible.cfg from example: %v", err)
		response := map[string]interface{}{
			"success": false,
			"message": "Failed to parse example ansible.cfg",
			"error":   err.Error(),
		}
		jsonData, _ := json.Marshal(response)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(jsonData)
		return
	}

	// Store the configuration globally
	ansibleConfig = config
	
	// Try to load inventory from the path specified in ansible.cfg
	var inventory *models.Inventory
	var inventoryLoaded bool
	
	if config.InventoryPath != "" {
		// Convert relative path from ansible.cfg to absolute path from example directory
		inventoryPath := filepath.Join("../example/ansible-kube", config.InventoryPath)
		
		// Try to read the inventory file
		if inventoryData, err := ioutil.ReadFile(inventoryPath); err == nil {
			// Get the directory containing the inventory file for loading group_vars/host_vars
			inventoryDir := filepath.Dir(inventoryPath)
			inventory, err = parser.ParseInventoryWithBasePath(inventoryData, inventoryDir)
			if err == nil {
				inventoryLoaded = true
				log.Printf("Successfully loaded example inventory from: %s", inventoryPath)
				
				// Save the inventory to our test-data directory
				if err := os.MkdirAll("test-data", 0755); err == nil {
					ioutil.WriteFile("test-data/inventory.yml", inventoryData, 0644)
				}
			} else {
				log.Printf("Failed to parse example inventory from %s: %v", inventoryPath, err)
			}
		} else {
			log.Printf("Failed to read example inventory file %s: %v", inventoryPath, err)
		}
	}

	responseData := map[string]interface{}{
		"config": config,
		"inventory_loaded": inventoryLoaded,
	}
	
	if inventoryLoaded {
		responseData["inventory"] = inventory
	}

	message := "Example ansible configuration loaded successfully"
	if inventoryLoaded {
		message += " and inventory loaded automatically"
	}
	
	response := map[string]interface{}{
		"success": true,
		"message": message,
		"data":    responseData,
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		http.Error(w, "Failed to marshal response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}