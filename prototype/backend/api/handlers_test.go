package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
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
	os.MkdirAll("../../test-data", 0755)
	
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
	os.MkdirAll("../../test-data", 0755)
	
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
	os.MkdirAll("../../test-data", 0755)
	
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

	// Check that file_type is "variables"
	if fileType, exists := response["file_type"]; !exists || fileType != "variables" {
		t.Errorf("response should have file_type 'variables', got: %v", fileType)
	}
}

// TestImportHandlerInvalidYAML tests importing invalid YAML
func TestImportHandlerInvalidYAML(t *testing.T) {
	// Create test data directory if it doesn't exist
	os.MkdirAll("../../test-data", 0755)
	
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

	// Check that file_type is "invalid"
	if fileType, exists := response["file_type"]; !exists || fileType != "invalid" {
		t.Errorf("response should have file_type 'invalid', got: %v", fileType)
	}
}

// TestMain sets up and tears down tests
func TestMain(m *testing.M) {
	// Run tests
	code := m.Run()
	
	// Clean up - remove test file if it was created
	os.Remove("../../test-data/inventory.yml")
	
	// Exit with the same code as the tests
	os.Exit(code)
}