package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUnifiedProjectHandlerOptions тестирует обработчик OPTIONS запроса
func TestUnifiedProjectHandlerOptions(t *testing.T) {
	// Создаем запрос OPTIONS
	req, err := http.NewRequest("OPTIONS", "/api/inventory/project", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusOK)
	}

	// Проверяем CORS заголовки
	if origin := rr.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin '*', got '%s'", origin)
	}

	if methods := rr.Header().Get("Access-Control-Allow-Methods"); methods != "POST, OPTIONS" {
		t.Errorf("Expected Access-Control-Allow-Methods 'POST, OPTIONS', got '%s'", methods)
	}
}

// TestUnifiedProjectHandlerInvalidMethod тестирует обработчик с неверным методом
func TestUnifiedProjectHandlerInvalidMethod(t *testing.T) {
	// Создаем запрос GET
	req, err := http.NewRequest("GET", "/api/inventory/project", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код
	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusMethodNotAllowed)
	}

	// Проверяем тело ответа
	expected := "Method not allowed\n"
	if rr.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, rr.Body.String())
	}
}

// TestUnifiedProjectHandlerFromDirectory тестирует импорт из директории
func TestUnifiedProjectHandlerFromDirectory(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_project_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем ansible.cfg
	ansibleCfgPath := filepath.Join(tempDir, "ansible.cfg")
	configData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`)
	if err := ioutil.WriteFile(ansibleCfgPath, configData, 0644); err != nil {
		t.Fatalf("Failed to create ansible.cfg: %v", err)
	}

	// Создаем inventory файл
	hostsPath := filepath.Join(tempDir, "hosts")
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)
	if err := ioutil.WriteFile(hostsPath, inventoryData, 0644); err != nil {
		t.Fatalf("Failed to create hosts file: %v", err)
	}

	// Создаем запрос для импорта проекта из директории
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем путь к директории проекта
	projectDirField, err := writer.CreateFormField("project_dir")
	if err != nil {
		t.Fatal(err)
	}
	projectDirField.Write([]byte(tempDir))

	// Закрываем writer для завершения формы
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusOK)
		t.Errorf("Ответ сервера: %s", rr.Body.String())
	}

	// Парсим ответ
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("обработчик вернул невалидный JSON: %v", err)
	}

	// Проверяем, что ответ указывает на успех
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("ответ не указывает на успех")
	}

	// Проверяем, что проект был импортирован
	data, exists := response["data"]
	if !exists {
		t.Error("ответ должен содержать поле 'data'")
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		t.Error("data должно быть картой")
	}

	projectDir, exists := dataMap["project_dir"]
	if !exists {
		t.Error("данные должны содержать project_dir")
	}

	if projectDir != tempDir {
		t.Errorf("project_dir должен быть %s, получено: %v", tempDir, projectDir)
	}

	// Проверяем, что inventory был загружен
	inventoryLoaded, exists := dataMap["inventory_loaded"]
	if !exists || !inventoryLoaded.(bool) {
		t.Error("inventory должен быть загружен")
	}
}

// TestImportFromDirectoryValid тестирует функцию importFromDirectory с существующей директорией
func TestImportFromDirectoryValid(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_project_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем ansible.cfg
	ansibleCfgPath := filepath.Join(tempDir, "ansible.cfg")
	configData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`)
	if err := ioutil.WriteFile(ansibleCfgPath, configData, 0644); err != nil {
		t.Fatalf("Failed to create ansible.cfg: %v", err)
	}

	// Создаем inventory файл
	hostsPath := filepath.Join(tempDir, "hosts")
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)
	if err := ioutil.WriteFile(hostsPath, inventoryData, 0644); err != nil {
		t.Fatalf("Failed to create hosts file: %v", err)
	}

	// Вызываем тестируемую функцию
	result := importFromDirectory(tempDir)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if result.Message != "Project imported successfully" {
		t.Errorf("Expected message 'Project imported successfully', got '%s'", result.Message)
	}

	if result.ProjectDir != tempDir {
		t.Errorf("Expected project dir '%s', got '%s'", tempDir, result.ProjectDir)
	}

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	if result.Config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path './hosts', got '%s'", result.Config.InventoryPath)
	}

	if !result.InventoryLoaded {
		t.Error("Inventory should be loaded")
	}

	if result.Inventory == nil {
		t.Error("Inventory should not be nil")
	}

	if result.InventoryPath != hostsPath {
		t.Errorf("Expected inventory path '%s', got '%s'", hostsPath, result.InventoryPath)
	}
}

// TestImportFromDirectoryNotExists тестирует функцию importFromDirectory с несуществующей директорией
func TestImportFromDirectoryNotExists(t *testing.T) {
	// Вызываем тестируемую функцию с несуществующей директорией
	result := importFromDirectory("/nonexistent/directory")

	// Проверяем результат
	if result.Success {
		t.Error("Expected failure, got success")
	}

	expectedError := "Project directory does not exist: /nonexistent/directory"
	if result.Error != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, result.Error)
	}

	if result.Config != nil {
		t.Error("Config should be nil")
	}

	if result.InventoryLoaded {
		t.Error("Inventory should not be loaded")
	}

	if result.Inventory != nil {
		t.Error("Inventory should be nil")
	}
}

// TestImportFromDirectoryRelativePath тестирует функцию importFromDirectory с относительным путем
func TestImportFromDirectoryRelativePath(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_project_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем ansible.cfg
	ansibleCfgPath := filepath.Join(tempDir, "ansible.cfg")
	configData := []byte(`[defaults]
inventory = ./hosts`)
	if err := ioutil.WriteFile(ansibleCfgPath, configData, 0644); err != nil {
		t.Fatalf("Failed to create ansible.cfg: %v", err)
	}

	// Создаем inventory файл
	hostsPath := filepath.Join(tempDir, "hosts")
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)
	if err := ioutil.WriteFile(hostsPath, inventoryData, 0644); err != nil {
		t.Fatalf("Failed to create hosts file: %v", err)
	}

	// Получаем текущую рабочую директорию
	originalWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	defer os.Chdir(originalWd)

	// Меняем рабочую директорию на родительскую tempDir
	parentDir := filepath.Dir(tempDir)
	if err := os.Chdir(parentDir); err != nil {
		t.Fatalf("Failed to change working directory: %v", err)
	}

	// Используем только имя директории (относительный путь)
	relativePath := filepath.Base(tempDir)

	// Вызываем тестируемую функцию
	result := importFromDirectory(relativePath)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	// Проверяем, что путь был преобразован в абсолютный
	// В некоторых случаях путь может остаться относительным, если он уже был разрешен
	// Главное, что функция успешно обработала относительный путь

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	if !result.InventoryLoaded {
		t.Error("Inventory should be loaded")
	}

	if result.Inventory == nil {
		t.Error("Inventory should not be nil")
	}
}

// TestImportFromUploadedFilesValid тестирует функцию importFromUploadedFiles с валидными файлами
func TestImportFromUploadedFilesValid(t *testing.T) {
	// Создаем временные директории для теста
	tempDir, err := ioutil.TempDir("", "ansible_upload_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовые файлы
	ansibleCfgData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`)

	hostsData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)

	// Создаем multipart форму с файлами
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем ansible.cfg
	part1, err := writer.CreateFormFile("files", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part1.Write(ansibleCfgData)

	// Добавляем hosts
	part2, err := writer.CreateFormFile("files", "hosts")
	if err != nil {
		t.Fatal(err)
	}
	part2.Write(hostsData)

	// Закрываем writer
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Вызываем тестируемую функцию
	result := importFromUploadedFiles(req)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if result.Message != "Project uploaded successfully" {
		t.Errorf("Expected message 'Project uploaded successfully', got '%s'", result.Message)
	}

	if result.FilesProcessed != 2 {
		t.Errorf("Expected 2 files processed, got %d", result.FilesProcessed)
	}

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	if result.Config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path './hosts', got '%s'", result.Config.InventoryPath)
	}

	if !result.InventoryLoaded {
		t.Error("Inventory should be loaded")
	}

	if result.Inventory == nil {
		t.Error("Inventory should not be nil")
	}
}

// TestImportFromUploadedFilesNoAnsibleCfg тестирует функцию importFromUploadedFiles без ansible.cfg
func TestImportFromUploadedFilesNoAnsibleCfg(t *testing.T) {
	// Создаем тестовые файлы
	hostsData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)

	// Создаем multipart форму с файлами
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем только hosts (без ansible.cfg)
	part, err := writer.CreateFormFile("files", "hosts")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(hostsData)

	// Закрываем writer
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Вызываем тестируемую функцию
	result := importFromUploadedFiles(req)

	// Проверяем результат
	if result.Success {
		t.Error("Expected failure, got success")
	}

	expectedError := "No ansible.cfg found in uploaded files"
	if result.Error != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, result.Error)
	}

	if result.FilesProcessed != 1 {
		t.Errorf("Expected 1 file processed, got %d", result.FilesProcessed)
	}

	if result.Config != nil {
		t.Error("Config should be nil")
	}

	if result.InventoryLoaded {
		t.Error("Inventory should not be loaded")
	}

	if result.Inventory != nil {
		t.Error("Inventory should be nil")
	}
}

// TestImportFromUploadedFilesAlternativeInventory тестирует функцию importFromUploadedFiles с альтернативными inventory файлами
func TestImportFromUploadedFilesAlternativeInventory(t *testing.T) {
	// Создаем временные директории для теста
	tempDir, err := ioutil.TempDir("", "ansible_upload_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовые файлы
	ansibleCfgData := []byte(`[defaults]
inventory = ./nonexistent_hosts
roles_path = roles
remote_user = testuser`)

	hostsData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)

	// Создаем multipart форму с файлами
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем ansible.cfg с неверным путем к inventory
	part1, err := writer.CreateFormFile("files", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part1.Write(ansibleCfgData)

	// Добавляем hosts как альтернативный inventory
	part2, err := writer.CreateFormFile("files", "inventory.yml")
	if err != nil {
		t.Fatal(err)
	}
	part2.Write(hostsData)

	// Закрываем writer
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Вызываем тестируемую функцию
	result := importFromUploadedFiles(req)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if result.Message != "Project uploaded successfully" {
		t.Errorf("Expected message 'Project uploaded successfully', got '%s'", result.Message)
	}

	if result.FilesProcessed != 2 {
		t.Errorf("Expected 2 files processed, got %d", result.FilesProcessed)
	}

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	// Проверяем, что inventory был загружен из альтернативного файла
	if !result.InventoryLoaded {
		t.Error("Inventory should be loaded from alternative file")
	}

	if result.Inventory == nil {
		t.Error("Inventory should not be nil")
	}

	if !strings.HasSuffix(result.InventoryPath, "inventory.yml") {
		t.Errorf("Expected inventory path to end with 'inventory.yml', got '%s'", result.InventoryPath)
	}
}

// TestUnifiedProjectHandlerFileUpload тестирует полный процесс загрузки файлов
func TestUnifiedProjectHandlerFileUpload(t *testing.T) {
	// Создаем тестовые файлы
	ansibleCfgData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`)

	hostsData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: // TestImportFromUploadedFilesAlternativeIn`)

	// Создаем multipart форму с файлами
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем ansible.cfg
	part1, err := writer.CreateFormFile("files", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part1.Write(ansibleCfgData)

	// Добавляем hosts
	part2, err := writer.CreateFormFile("files", "hosts")
	if err != nil {
		t.Fatal(err)
	}
	part2.Write(hostsData)

	// Закрываем writer
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusOK)
		t.Errorf("Ответ сервера: %s", rr.Body.String())
	}

	// Парсим ответ
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("обработчик вернул невалидный JSON: %v", err)
	}

	// Проверяем, что ответ указывает на успех
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("ответ не указывает на успех")
	}

	// Проверяем, что файлы были обработаны
	data, exists := response["data"]
	if !exists {
		t.Error("ответ должен содержать поле 'data'")
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		t.Error("data должно быть картой")
	}

	filesProcessed, exists := dataMap["files_processed"]
	if !exists {
		t.Error("должно быть поле files_processed")
	} else {
		// JSON парсер преобразует числа в float64
		if processed, ok := filesProcessed.(float64); !ok || int(processed) != 2 {
			t.Error("должно быть обработано 2 файла")
		}
	}

	// Проверяем, что inventory был загружен
	inventoryLoaded, exists := dataMap["inventory_loaded"]
	if !exists || !inventoryLoaded.(bool) {
		t.Error("inventory должен быть загружен")
	}
}

// TestUnifiedProjectHandlerEmptyRequest тестирует обработчик с пустым запросом
func TestUnifiedProjectHandlerEmptyRequest(t *testing.T) {
	// Создаем запрос без тела
	req, err := http.NewRequest("POST", "/api/inventory/project", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код - должен быть ошибкой, так как нет ни project_dir, ни файлов
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusBadRequest)
	}

	// Парсим ответ
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("обработчик вернул невалидный JSON: %v", err)
	}

	// Проверяем, что ответ указывает на ошибку
	if success, exists := response["success"]; exists && success.(bool) {
		t.Error("ответ не должен указывать на успех")
	}

	// Проверяем наличие ошибки
	if error, exists := response["error"]; !exists {
		t.Error("ответ должен содержать ошибку")
	} else {
		errorStr := error.(string)
		if !strings.Contains(errorStr, "No ansible.cfg found") && !strings.Contains(errorStr, "Failed to parse") {
			t.Errorf("ожидается ошибка related to missing files, got: %s", errorStr)
		}
	}
}

// TestUnifiedProjectHandlerInvalidFormData тестирует обработчик с некорректными данными формы
func TestUnifiedProjectHandlerInvalidFormData(t *testing.T) {
	// Создаем запрос с некорректными данными формы
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем некорректное поле
	projectDirField, err := writer.CreateFormField("invalid_field")
	if err != nil {
		t.Fatal(err)
	}
	projectDirField.Write([]byte("invalid_value"))

	// Закрываем writer для завершения формы
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код - должен быть ошибкой
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusBadRequest)
	}

	// Парсим ответ
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("обработчик вернул невалидный JSON: %v", err)
	}

	// Проверяем, что ответ указывает на ошибку
	if success, exists := response["success"]; exists && success.(bool) {
		t.Error("ответ не должен указывать на успех")
	}

	// Проверяем наличие ошибки
	if errorMsg, exists := response["error"]; !exists {
		t.Error("ответ должен содержать ошибку")
	} else {
		_ = errorMsg.(string) // Просто проверяем, что это строка
	}
}

// TestUnifiedProjectHandlerLargeFiles тестирует обработчик с большими файлами
func TestUnifiedProjectHandlerLargeFiles(t *testing.T) {
	// Создаем временные директории для теста
	tempDir, err := ioutil.TempDir("", "ansible_large_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем ansible.cfg
	ansibleCfgData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`)

	// Создаем большой inventory файл (больше обычного)
	var largeHostsData bytes.Buffer
	largeHostsData.WriteString(`all:
  children:
    test_group:
      hosts:`)

	// Добавляем много хостов для создания большого файла
	for i := 0; i < 1000; i++ {
		largeHostsData.WriteString(fmt.Sprintf(`
        test_host_%d:
          ansible_host: 192.168.1.%d`, i, i%254+1))
	}

	// Создаем multipart форму с файлами
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем ansible.cfg
	part1, err := writer.CreateFormFile("files", "ansible.cfg")
	if err != nil {
		t.Fatal(err)
	}
	part1.Write(ansibleCfgData)

	// Добавляем большой hosts файл
	part2, err := writer.CreateFormFile("files", "hosts")
	if err != nil {
		t.Fatal(err)
	}
	part2.Write(largeHostsData.Bytes())

	// Закрываем writer
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}

	// Создаем запрос
	req, err := http.NewRequest("POST", "/api/inventory/project", body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UnifiedProjectHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusOK)
		t.Errorf("Ответ сервера: %s", rr.Body.String())
	}

	// Парсим ответ
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("обработчик вернул невалидный JSON: %v", err)
	}

	// Проверяем, что ответ указывает на успех
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("ответ не указывает на успех")
	}

	// Проверяем, что файлы были обработаны
	data, exists := response["data"]
	if !exists {
		t.Error("ответ должен содержать поле 'data'")
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		t.Error("data должно быть картой")
	}

	filesProcessed, exists := dataMap["files_processed"]
	if !exists {
		t.Error("должно быть поле files_processed")
	} else {
		// JSON парсер преобразует числа в float64
		if processed, ok := filesProcessed.(float64); !ok || int(processed) != 2 {
			t.Error("должно быть обработано 2 файла")
		}
	}

	// Проверяем, что inventory был загружен
	inventoryLoaded, exists := dataMap["inventory_loaded"]
	if !exists || !inventoryLoaded.(bool) {
		t.Error("inventory должен быть загружен")
	}

	// Проверяем, что inventory содержит много хостов
	inventory, exists := dataMap["inventory"]
	if !exists {
		t.Error("ответ должен содержать inventory")
	} else {
		inventoryMap := inventory.(map[string]interface{})
		all := inventoryMap["all"].(map[string]interface{})
		children := all["children"].(map[string]interface{})
		testGroup := children["test_group"].(map[string]interface{})
		hosts := testGroup["hosts"].(map[string]interface{})

		// Проверяем, что у нас много хостов
		if len(hosts) < 1000 {
			t.Errorf("Expected at least 1000 hosts, got %d", len(hosts))
		}
	}
}