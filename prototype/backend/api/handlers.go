package api

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"prototype/backend/models"
	"prototype/backend/parser"
	"strings"

	"gopkg.in/yaml.v3"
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
	// Try to load inventory from file if it exists
	if inventoryData, err := ioutil.ReadFile("../../data/inventory.yml"); err == nil {
		// Parse the inventory file with variable loading
		inventory, parseErr := parser.ParseInventoryWithBasePath(inventoryData, ".")
		if parseErr == nil {
			// Return the parsed inventory
			jsonData, marshalErr := json.Marshal(inventory)
			if marshalErr != nil {
				log.Printf("Failed to marshal inventory: %v", marshalErr)
				// Fall back to empty inventory
				goto emptyInventory
			}

			w.WriteHeader(http.StatusOK)
			w.Write(jsonData)
			return
		} else {
			log.Printf("Failed to parse inventory: %v", parseErr)
		}
	}

	// Always return empty inventory by default
emptyInventory:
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
	if err := os.MkdirAll("../../data", 0755); err != nil {
		log.Printf("Failed to create data directory: %v", err)
		http.Error(w, "Failed to create data directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = ioutil.WriteFile("../../data/inventory.yml", body, 0644)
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
				"success":   false,
				"message":   "Failed to parse inventory file",
				"error":     err.Error(),
				"filename":  fileHeader.Filename,
				"file_type": "inventory_yaml",
			}
			statusCode = http.StatusBadRequest
			break
		}

		// Save the inventory to file
		if err := os.MkdirAll("../../data", 0755); err != nil {
			log.Printf("Failed to create data directory: %v", err)
			http.Error(w, "Failed to create data directory: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err = ioutil.WriteFile("../../data/inventory.yml", fileBytes, 0644)
		if err != nil {
			log.Printf("Failed to save inventory: %v", err)
			http.Error(w, "Failed to save inventory: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Save the inventory to a global variable so it can be retrieved via GET
		// We need to store this in memory or implement a proper session/state management
		// For now, we'll include the full inventory data in the response

		response = map[string]interface{}{
			"success": true,
			"message": "Inventory imported successfully",
			"data": map[string]interface{}{
				"inventory":        inventory,
				"inventory_loaded": true,
			},
			"filename":  fileHeader.Filename,
			"file_type": "inventory_yaml",
		}
		statusCode = http.StatusOK

	case "ansible_cfg":
		// Parse ansible.cfg
		config, err := parser.ParseAnsibleConfig(fileBytes)
		if err != nil {
			log.Printf("Failed to parse ansible.cfg: %v", err)
			response = map[string]interface{}{
				"success":   false,
				"message":   "Failed to parse ansible.cfg file",
				"error":     err.Error(),
				"filename":  fileHeader.Filename,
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
			// Get base directory from form or use current directory as fallback
			baseDir := r.FormValue("base_dir")
			if baseDir == "" {
				baseDir = "."
			}

			// Handle relative paths - resolve them relative to base directory
			inventoryPath := config.InventoryPath
			if !filepath.IsAbs(inventoryPath) {
				// Join with base directory to get absolute path
				inventoryPath = filepath.Join(baseDir, inventoryPath)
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

					// Save the inventory to our data directory
					if err := os.MkdirAll("../../data", 0755); err == nil {
						ioutil.WriteFile("../../data/inventory.yml", inventoryData, 0644)
					}
				} else {
					log.Printf("Failed to parse inventory from %s: %v", inventoryPath, err)
				}
			} else {
				log.Printf("Failed to read inventory file %s: %v", inventoryPath, err)
			}
		}

		responseData := map[string]interface{}{
			"config":           config,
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
			"success":   true,
			"message":   message,
			"data":      responseData,
			"filename":  fileHeader.Filename,
			"file_type": "ansible_cfg",
		}
		statusCode = http.StatusOK

	case "variables_yaml":
		response = map[string]interface{}{
			"success":   false,
			"message":   "File is not a valid Ansible inventory. It appears to be a variables file.",
			"error":     "Invalid inventory structure",
			"filename":  fileHeader.Filename,
			"file_type": "variables_yaml",
		}
		statusCode = http.StatusBadRequest

	default:
		response = map[string]interface{}{
			"success":   false,
			"message":   "File format not supported or invalid",
			"error":     "Unsupported file type",
			"filename":  fileHeader.Filename,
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

// ImportProjectHandler удален и заменен на UnifiedProjectHandler
// Функциональность перенесена в unified_import_handler.go

// UploadProjectHandler удален и заменен на UnifiedProjectHandler
// Функциональность перенесена в unified_import_handler.go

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
	ansibleCfgPath := "../../../example/ansible.cfg"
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
		inventoryPath := filepath.Join("../../../example", config.InventoryPath)

		// Try to read the inventory file
		if inventoryData, err := ioutil.ReadFile(inventoryPath); err == nil {
			// Get the directory containing the inventory file for loading group_vars/host_vars
			inventoryDir := filepath.Dir(inventoryPath)
			inventory, err = parser.ParseInventoryWithBasePath(inventoryData, inventoryDir)
			if err == nil {
				inventoryLoaded = true
				log.Printf("Successfully loaded example inventory from: %s", inventoryPath)

				// Save the inventory to our data directory
				if err := os.MkdirAll("../../../data", 0755); err == nil {
					ioutil.WriteFile("../../../data/inventory.yml", inventoryData, 0644)
				}
			} else {
				log.Printf("Failed to parse example inventory from %s: %v", inventoryPath, err)
			}
		} else {
			log.Printf("Failed to read example inventory file %s: %v", inventoryPath, err)
		}
	}

	responseData := map[string]interface{}{
		"config":           config,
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

// VariableHandler handles variable update requests
func VariableHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only allow PUT requests for updating variables
	if r.Method != "PUT" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read the request body
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		http.Error(w, "Failed to read request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Parse the request
	var request struct {
		GroupName    string      `json:"group_name"`
		VariableName string      `json:"variable_name"`
		Value        interface{} `json:"value"`
	}

	if err := json.Unmarshal(body, &request); err != nil {
		log.Printf("Failed to parse request: %v", err)
		http.Error(w, "Failed to parse request: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate request
	if request.GroupName == "" || request.VariableName == "" {
		http.Error(w, "group_name and variable_name are required", http.StatusBadRequest)
		return
	}

	// Determine the path to the group_vars file
	var groupVarsPath string
	if ansibleConfig != nil && ansibleConfig.InventoryPath != "" {
		// Use the inventory path from ansible.cfg to determine group_vars location
		inventoryDir := filepath.Dir(ansibleConfig.InventoryPath)
		groupVarsPath = filepath.Join(inventoryDir, "group_vars", request.GroupName, "vars.yml")
	} else {
		// Fallback to inventory/group_vars directory
		groupVarsPath = filepath.Join("inventory", "group_vars", request.GroupName, "vars.yml")
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(groupVarsPath), 0755); err != nil {
		log.Printf("Failed to create group_vars directory: %v", err)
		http.Error(w, "Failed to create group_vars directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Read existing variables file or create new one
	var variables map[string]interface{}
	if data, err := ioutil.ReadFile(groupVarsPath); err == nil {
		if err := yaml.Unmarshal(data, &variables); err != nil {
			log.Printf("Failed to parse existing variables file: %v", err)
			// Start with empty variables if file is corrupted
			variables = make(map[string]interface{})
		}
	} else {
		// Create new variables map
		variables = make(map[string]interface{})
	}

	// Update the variable
	variables[request.VariableName] = request.Value

	// Marshal back to YAML
	yamlData, err := yaml.Marshal(variables)
	if err != nil {
		log.Printf("Failed to marshal variables: %v", err)
		http.Error(w, "Failed to marshal variables: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Write to file
	if err := ioutil.WriteFile(groupVarsPath, yamlData, 0644); err != nil {
		log.Printf("Failed to write variables file: %v", err)
		http.Error(w, "Failed to write variables file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully updated variable %s for group %s in %s",
		request.VariableName, request.GroupName, groupVarsPath)

	// Return success response
	response := map[string]interface{}{
		"success":       true,
		"message":       "Variable updated successfully",
		"group_name":    request.GroupName,
		"variable_name": request.VariableName,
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

// ImportFolderHandler handles importing an entire Ansible project folder via drag-and-drop
func ImportFolderHandler(w http.ResponseWriter, r *http.Request) {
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

	// Parse multipart form with max memory of 100MB (for larger projects)
	err := r.ParseMultipartForm(100 << 20)
	if err != nil {
		log.Printf("Failed to parse multipart form: %v", err)
		http.Error(w, "Failed to parse multipart form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Create temporary directory for uploaded project
	tempDir, err := ioutil.TempDir("", "ansible-project-*")
	if err != nil {
		log.Printf("Failed to create temporary directory: %v", err)
		http.Error(w, "Failed to create temporary directory: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tempDir) // Clean up when done

	// Process uploaded files
	files := r.MultipartForm.File["files"]
	filesProcessed := 0

	// Track project structure
	var ansibleCfgPath string
	var inventoryFiles []string
	var groupVarsDirs []string
	var hostVarsDirs []string
	var rolesDirs []string

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			log.Printf("Failed to open uploaded file %s: %v", fileHeader.Filename, err)
			continue
		}

		// Create the full path for the file maintaining directory structure
		fullPath := filepath.Join(tempDir, fileHeader.Filename)

		// Create directory structure if needed
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			log.Printf("Failed to create directory for %s: %v", fileHeader.Filename, err)
			file.Close()
			continue
		}

		// Write file to temporary directory
		fileBytes, err := ioutil.ReadAll(file)
		if err != nil {
			log.Printf("Failed to read uploaded file %s: %v", fileHeader.Filename, err)
			file.Close()
			continue
		}

		if err := ioutil.WriteFile(fullPath, fileBytes, 0644); err != nil {
			log.Printf("Failed to write uploaded file %s: %v", fileHeader.Filename, err)
			file.Close()
			continue
		}

		file.Close()
		filesProcessed++

		// Track important files and directories
		if fileHeader.Filename == "ansible.cfg" {
			ansibleCfgPath = fullPath
		} else if strings.Contains(fileHeader.Filename, "hosts") ||
			strings.Contains(fileHeader.Filename, "inventory") ||
			strings.HasSuffix(fileHeader.Filename, ".yml") ||
			strings.HasSuffix(fileHeader.Filename, ".yaml") {
			// Check if it's likely an inventory file
			if !strings.Contains(fileHeader.Filename, "group_vars") &&
				!strings.Contains(fileHeader.Filename, "host_vars") &&
				!strings.Contains(fileHeader.Filename, "roles") {
				inventoryFiles = append(inventoryFiles, fullPath)
			}
		}

		// Track Ansible directory structure
		if strings.Contains(fileHeader.Filename, "group_vars") {
			groupVarsDirs = append(groupVarsDirs, filepath.Dir(fullPath))
		}
		if strings.Contains(fileHeader.Filename, "host_vars") {
			hostVarsDirs = append(hostVarsDirs, filepath.Dir(fullPath))
		}
		if strings.Contains(fileHeader.Filename, "roles") {
			rolesDirs = append(rolesDirs, filepath.Dir(fullPath))
		}

		log.Printf("Processed file: %s", fileHeader.Filename)
	}

	// Validate project structure
	if ansibleCfgPath == "" {
		log.Printf("No ansible.cfg found in uploaded files")
		response := map[string]interface{}{
			"success":         false,
			"message":         "No ansible.cfg found in uploaded files",
			"error":           "Missing ansible.cfg",
			"files_processed": filesProcessed,
		}
		jsonData, _ := json.Marshal(response)
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonData)
		return
	}

	// Parse ansible.cfg
	configData, err := ioutil.ReadFile(ansibleCfgPath)
	if err != nil {
		log.Printf("Failed to read ansible.cfg from uploaded files: %v", err)
		response := map[string]interface{}{
			"success":         false,
			"message":         "Failed to read ansible.cfg from uploaded files",
			"error":           err.Error(),
			"files_processed": filesProcessed,
		}
		jsonData, _ := json.Marshal(response)
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonData)
		return
	}

	config, err := parser.ParseAnsibleConfig(configData)
	if err != nil {
		log.Printf("Failed to parse ansible.cfg from uploaded files: %v", err)
		response := map[string]interface{}{
			"success":         false,
			"message":         "Failed to parse ansible.cfg from uploaded files",
			"error":           err.Error(),
			"files_processed": filesProcessed,
		}
		jsonData, _ := json.Marshal(response)
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonData)
		return
	}

	// Store the configuration globally
	ansibleConfig = config

	// Try to load inventory from the path specified in ansible.cfg
	var inventory *models.Inventory
	var inventoryLoaded bool
	var inventoryPath string

	if config.InventoryPath != "" {
		// Handle relative paths - resolve them relative to temporary directory
		inventoryPath = config.InventoryPath
		if !filepath.IsAbs(inventoryPath) {
			// Join with temporary directory to get absolute path
			inventoryPath = filepath.Join(tempDir, inventoryPath)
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

				// Save the inventory to our data directory
				if err := os.MkdirAll("../../../data", 0755); err == nil {
					ioutil.WriteFile("../../../data/inventory.yml", inventoryData, 0644)
				}
			} else {
				log.Printf("Failed to parse inventory from %s: %v", inventoryPath, err)
			}
		} else {
			log.Printf("Failed to read inventory file %s: %v", inventoryPath, err)

			// Try to find inventory files in the uploaded files
			if len(inventoryFiles) > 0 {
				log.Printf("Trying alternative inventory files: %v", inventoryFiles)
				for _, altInvPath := range inventoryFiles {
					if inventoryData, err := ioutil.ReadFile(altInvPath); err == nil {
						inventoryDir := filepath.Dir(altInvPath)
						inventory, err = parser.ParseInventoryWithBasePath(inventoryData, inventoryDir)
						if err == nil {
							inventoryLoaded = true
							inventoryPath = altInvPath
							log.Printf("Successfully loaded inventory from alternative path: %s", altInvPath)

							// Save the inventory to our data directory
							if err := os.MkdirAll("../../../data", 0755); err == nil {
								ioutil.WriteFile("../../../data/inventory.yml", inventoryData, 0644)
							}
							break
						}
					}
				}
			}
		}
	}

	// Prepare response data
	responseData := map[string]interface{}{
		"config":           config,
		"inventory_loaded": inventoryLoaded,
		"files_processed":  filesProcessed,
		"temp_dir":         tempDir, // Store temp dir for debugging
		"project_structure": map[string]interface{}{
			"ansible_cfg": ansibleCfgPath,
			"inventory":   inventoryPath,
			"group_vars":  groupVarsDirs,
			"host_vars":   hostVarsDirs,
			"roles":       rolesDirs,
		},
	}

	if inventoryLoaded {
		responseData["inventory"] = inventory
	}

	message := "Ansible project folder imported successfully"
	if inventoryLoaded {
		message += " and inventory loaded automatically"
	} else {
		message += " but inventory could not be loaded"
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
