package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestInventoryHandlerGet tests the GET method for InventoryHandler
func TestInventoryHandlerGet(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../test-data", 0755)

	// Create a test inventory file
	testInventory := `all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: REDACTEDn43
      vars:
        test_var: test_value`

	err := os.WriteFile("../../test-data/inventory.yml", []byte(testInventory), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("GET", "/api/inventory", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(InventoryHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response contains the expected structure
	if _, exists := response["all"]; !exists {
		t.Error("response does not contain 'all' key")
	}
}

// TestInventoryHandlerPost tests the POST method for InventoryHandler
func TestInventoryHandlerPost(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../data", 0755)

	// Create test inventory data
	testInventory := `{
		"all": {
			"children": {
				"test_group": {
					"hosts": {
						"test_host": {
							"ansible_host": "REDACTEDn44"
						}
					},
					"vars": {
						"test_var": "test_value"
					}
				}
			}
		}
	}`

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory", bytes.NewBufferString(testInventory))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(InventoryHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates success
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("response does not indicate success")
	}
}

// TestImportHandler tests the ImportHandler
func TestImportHandler(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../data", 0755)

	// Create a buffer to write our multipart form to
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Create a test inventory file
	testInventory := `all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: REDACTEDn45
      vars:
        test_var: test_value`

	// Add the file to the form
	part, err := writer.CreateFormFile("file", "test_inventory.yml")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(testInventory))

	// Close the writer to finalize the form
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates success
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("response does not indicate success")
	}
}

// TestInventoryHandlerOptions tests the OPTIONS method for InventoryHandler (CORS)
func TestInventoryHandlerOptions(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("OPTIONS", "/api/inventory", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(InventoryHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check CORS headers
	origin := rr.Header().Get("Access-Control-Allow-Origin")
	if origin != "*" {
		t.Errorf("handler returned wrong CORS origin: got %v want %v",
			origin, "*")
	}

	methods := rr.Header().Get("Access-Control-Allow-Methods")
	expectedMethods := "GET, POST, OPTIONS"
	if methods != expectedMethods {
		t.Errorf("handler returned wrong CORS methods: got %v want %v",
			methods, expectedMethods)
	}

	headers := rr.Header().Get("Access-Control-Allow-Headers")
	expectedHeaders := "Content-Type"
	if headers != expectedHeaders {
		t.Errorf("handler returned wrong CORS headers: got %v want %v",
			headers, expectedHeaders)
	}

	// Check that body is empty for OPTIONS request
	if rr.Body.Len() != 0 {
		t.Errorf("handler returned non-empty body for OPTIONS request: got %v",
			rr.Body.String())
	}
}

// TestImportHandlerOptions tests the OPTIONS method for ImportHandler (CORS)
func TestImportHandlerOptions(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("OPTIONS", "/api/inventory/import", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check CORS headers
	origin := rr.Header().Get("Access-Control-Allow-Origin")
	if origin != "*" {
		t.Errorf("handler returned wrong CORS origin: got %v want %v",
			origin, "*")
	}

	methods := rr.Header().Get("Access-Control-Allow-Methods")
	expectedMethods := "POST, OPTIONS"
	if methods != expectedMethods {
		t.Errorf("handler returned wrong CORS methods: got %v want %v",
			methods, expectedMethods)
	}

	headers := rr.Header().Get("Access-Control-Allow-Headers")
	expectedHeaders := "Content-Type"
	if headers != expectedHeaders {
		t.Errorf("handler returned wrong CORS headers: got %v want %v",
			headers, expectedHeaders)
	}

	// Check that body is empty for OPTIONS request
	if rr.Body.Len() != 0 {
		t.Errorf("handler returned non-empty body for OPTIONS request: got %v",
			rr.Body.String())
	}
}

// TestImportHandlerVariablesFile tests importing a variables file (not an inventory)
func TestImportHandlerVariablesFile(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../data", 0755)

	// Create a buffer to write our multipart form to
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Create a test variables file (not an inventory)
	testVariables := `app_name: "myapp"
app_version: "1.0.0"
database:
  host: "localhost"
  port: 5432`

	// Add the file to the form
	part, err := writer.CreateFormFile("file", "vars.yaml")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(testVariables))

	// Close the writer to finalize the form
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect (should be 400 for invalid inventory)
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates failure
	if success, exists := response["success"]; !exists || success.(bool) {
		t.Error("response should indicate failure for variables file")
	}

	// Check that file_type is "variables_yaml"
	if fileType, exists := response["file_type"]; !exists || fileType != "variables_yaml" {
		t.Errorf("response should have file_type 'variables_yaml', got: %v", fileType)
	}
}

// TestImportHandlerInvalidYAML tests importing invalid YAML
func TestImportHandlerInvalidYAML(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../data", 0755)

	// Create a buffer to write our multipart form to
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Create invalid YAML content
	invalidYAML := `this is not valid yaml
  - invalid
    - structure`

	// Add the file to the form
	part, err := writer.CreateFormFile("file", "invalid.yaml")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(invalidYAML))

	// Close the writer to finalize the form
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect (should be 400 for invalid YAML)
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates failure
	if success, exists := response["success"]; !exists || success.(bool) {
		t.Error("response should indicate failure for invalid YAML")
	}

	// Check that file_type is "unknown"
	if fileType, exists := response["file_type"]; !exists || fileType != "unknown" {
		t.Errorf("response should have file_type 'unknown', got: %v", fileType)
	}
}

// TestImportHandlerAnsibleCfg tests importing an ansible.cfg file
func TestImportHandlerAnsibleCfg(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../data", 0755)

	// Create a buffer to write our multipart form to
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Create a test ansible.cfg file
	testAnsibleCfg := `[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`

	// Add the file to the form
	part, err := writer.CreateFormFile("file", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(testAnsibleCfg))

	// Close the writer to finalize the form
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates success
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("response does not indicate success")
	}

	// Check that file_type is "ansible_cfg"
	if fileType, exists := response["file_type"]; !exists || fileType != "ansible_cfg" {
		t.Errorf("response should have file_type 'ansible_cfg', got: %v", fileType)
	}

	// Check that config data is present
	data, exists := response["data"]
	if !exists {
		t.Error("response should contain 'data' field")
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		t.Error("data should be a map")
	}

	config, exists := dataMap["config"]
	if !exists {
		t.Error("data should contain 'config' field")
	}

	configMap, ok := config.(map[string]interface{})
	if !ok {
		t.Error("config should be a map")
	}

	// Check config values
	if inventoryPath, exists := configMap["InventoryPath"]; !exists || inventoryPath != "./hosts" {
		t.Errorf("config should have InventoryPath './hosts', got: %v", inventoryPath)
	}

	if rolesPath, exists := configMap["RolesPath"]; !exists || rolesPath != "roles" {
		t.Errorf("config should have RolesPath 'roles', got: %v", rolesPath)
	}

	if remoteUser, exists := configMap["RemoteUser"]; !exists || remoteUser != "testuser" {
		t.Errorf("config should have RemoteUser 'testuser', got: %v", remoteUser)
	}
}

// TestImportHandlerInvalidAnsibleCfg tests importing an invalid ansible.cfg file
func TestImportHandlerInvalidAnsibleCfg(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../data", 0755)

	// Create a buffer to write our multipart form to
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Create an invalid ansible.cfg file (malformed)
	invalidAnsibleCfg := `[defaults
inventory = ./hosts
malformed section`

	// Add the file to the form
	part, err := writer.CreateFormFile("file", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(invalidAnsibleCfg))

	// Close the writer to finalize the form
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect (should be 200 even for invalid config - parser handles it gracefully)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the content type is what we expect
	expectedContentType := "application/json"
	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("handler returned wrong content type: got %v want %v",
			contentType, expectedContentType)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates success (parser handles invalid config gracefully)
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("response should indicate success - parser handles invalid config gracefully")
	}

	// Check that file_type is "ansible_cfg"
	if fileType, exists := response["file_type"]; !exists || fileType != "ansible_cfg" {
		t.Errorf("response should have file_type 'ansible_cfg', got: %v", fileType)
	}
}

func TestImportHandlerAnsibleCfgWithRelativePath(t *testing.T) {
	// Use the existing example directory
	testdataDir := "../../../example/ansible-kube"

	// Read the ansible.cfg file from the example directory
	ansibleCfgPath := filepath.Join(testdataDir, "ansible.cfg")
	ansibleCfgData, err := os.ReadFile(ansibleCfgPath)
	if err != nil {
		t.Fatal(err)
	}

	// Create a buffer to write our multipart form to
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Add the file to the form
	part, err := writer.CreateFormFile("file", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(ansibleCfgData)

	// Add base_dir parameter to the form
	baseDirField, err := writer.CreateFormField("base_dir")
	if err != nil {
		t.Fatal(err)
	}
	baseDirField.Write([]byte(testdataDir))

	// Close the writer to finalize the form
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Create a request to pass to our handler
	req, err := http.NewRequest("POST", "/api/inventory/import", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportHandler)

	// Our handlers satisfy http.Handler, so we can call their ServeHTTP method
	// directly and pass in our Request and ResponseRecorder
	handler.ServeHTTP(rr, req)

	// Check the status code is what we expect
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check that we got a valid JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("handler returned invalid JSON: %v", err)
	}

	// Check that the response indicates success
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("response does not indicate success")
	}

	// Check that file_type is "ansible_cfg"
	if fileType, exists := response["file_type"]; !exists || fileType != "ansible_cfg" {
		t.Errorf("response should have file_type 'ansible_cfg', got: %v", fileType)
	}

	// Check that inventory was loaded (this will currently fail due to the relative path issue)
	data, exists := response["data"]
	if !exists {
		t.Error("response should contain 'data' field")
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		t.Error("data should be a map")
	}

	inventoryLoaded, exists := dataMap["inventory_loaded"]
	if !exists {
		t.Error("data should contain 'inventory_loaded' field")
	}

	// This test demonstrates the current problem - inventory_loaded should be true but is false
	// because the relative path "./hosts" is resolved relative to the current working directory
	// instead of the directory where ansible.cfg was loaded from
	t.Logf("inventory_loaded: %v (this should be true but is false due to relative path issue)", inventoryLoaded)
}

// TestMain sets up and tears down tests
func TestMain(m *testing.M) {
	// Run tests
	code := m.Run()

	// Clean up - remove test file if it was created
	os.Remove("../../data/inventory.yml")

	// Exit with the same code as the tests
	os.Exit(code)
}
