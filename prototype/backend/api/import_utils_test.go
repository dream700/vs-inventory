package api

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"prototype/backend/models"
	"prototype/backend/parser"
)

// TestProcessAnsibleConfigValid тестирует функцию processAnsibleConfig с валидными данными
func TestProcessAnsibleConfigValid(t *testing.T) {
	// Создаем временные директории и файлы для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовый ansible.cfg
	configData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser`)

	// Создаем тестовый inventory файл
	hostsPath := filepath.Join(tempDir, "hosts")
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: 192.168.1.1`)
	if err := ioutil.WriteFile(hostsPath, inventoryData, 0644); err != nil {
		t.Fatalf("Failed to create inventory file: %v", err)
	}

	// Вызываем тестируемую функцию
	result := processAnsibleConfig(configData, tempDir)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	if result.Config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path './hosts', got '%s'", result.Config.InventoryPath)
	}

	if result.Config.RolesPath != "roles" {
		t.Errorf("Expected roles path 'roles', got '%s'", result.Config.RolesPath)
	}

	if result.Config.RemoteUser != "testuser" {
		t.Errorf("Expected remote user 'testuser', got '%s'", result.Config.RemoteUser)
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

// TestProcessAnsibleConfigInvalid тестирует функцию processAnsibleConfig с невалидными данными
func TestProcessAnsibleConfigInvalid(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем невалидный ansible.cfg с отсутствующей закрывающей скобкой
	configData := []byte(`[defaults
inventory = ./hosts`)

	// Вызываем тестируемую функцию
	result := processAnsibleConfig(configData, tempDir)

	// Проверяем результат - парсер ansible.cfg обрабатывает невалидные данные без ошибок,
	// просто игнорируя невалидные строки
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if result.Error != "" {
		t.Errorf("Error should be empty, got: %s", result.Error)
	}

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	// Проверяем, что конфиг пустой, так как невалидная секция была проигнорирована
	if result.Config.InventoryPath != "" {
		t.Errorf("Expected empty inventory path, got '%s'", result.Config.InventoryPath)
	}

	if result.InventoryLoaded {
		t.Error("Inventory should not be loaded")
	}

	if result.Inventory != nil {
		t.Error("Inventory should be nil")
	}
}

// TestProcessAnsibleConfigRelativePath тестирует функцию processAnsibleConfig с относительным путем к inventory
func TestProcessAnsibleConfigRelativePath(t *testing.T) {
	// Создаем временные директории и файлы для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовый ansible.cfg с относительным путем
	configData := []byte(`[defaults]
inventory = ./hosts`)

	// Создаем тестовый inventory файл
	hostsPath := filepath.Join(tempDir, "hosts")
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: 192.168.1.1`)
	if err := ioutil.WriteFile(hostsPath, inventoryData, 0644); err != nil {
		t.Fatalf("Failed to create inventory file: %v", err)
	}

	// Вызываем тестируемую функцию
	result := processAnsibleConfig(configData, tempDir)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if !result.InventoryLoaded {
		t.Error("Inventory should be loaded")
	}

	if result.InventoryPath != hostsPath {
		t.Errorf("Expected inventory path '%s', got '%s'", hostsPath, result.InventoryPath)
	}
}

// TestProcessAnsibleConfigAbsolutePath тестирует функцию processAnsibleConfig с абсолютным путем к inventory
func TestProcessAnsibleConfigAbsolutePath(t *testing.T) {
	// Создаем временные директории и файлы для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовый inventory файл
	hostsPath := filepath.Join(tempDir, "hosts")
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: 192.168.1.1`)
	if err := ioutil.WriteFile(hostsPath, inventoryData, 0644); err != nil {
		t.Fatalf("Failed to create inventory file: %v", err)
	}

	// Создаем тестовый ansible.cfg с абсолютным путем
	configData := []byte(`[defaults]
inventory = ` + hostsPath)

	// Вызываем тестируемую функцию
	result := processAnsibleConfig(configData, tempDir)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if !result.InventoryLoaded {
		t.Error("Inventory should be loaded")
	}

	if result.InventoryPath != hostsPath {
		t.Errorf("Expected inventory path '%s', got '%s'", hostsPath, result.InventoryPath)
	}
}

// TestProcessAnsibleConfigNoInventory тестирует функцию processAnsibleConfig без inventory
func TestProcessAnsibleConfigNoInventory(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовый ansible.cfg без inventory
	configData := []byte(`[defaults]
roles_path = roles
remote_user = testuser`)

	// Вызываем тестируемую функцию
	result := processAnsibleConfig(configData, tempDir)

	// Проверяем результат
	if !result.Success {
		t.Errorf("Expected success, got failure: %s", result.Error)
	}

	if result.Config == nil {
		t.Error("Config should not be nil")
	}

	if result.Config.InventoryPath != "" {
		t.Errorf("Expected empty inventory path, got '%s'", result.Config.InventoryPath)
	}

	if result.InventoryLoaded {
		t.Error("Inventory should not be loaded")
	}

	if result.Inventory != nil {
		t.Error("Inventory should be nil")
	}
}

// TestSaveInventoryToDataDir тестирует функцию saveInventoryToDataDir
func TestSaveInventoryToDataDir(t *testing.T) {
	// Создаем временные директории для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем директорию data внутри tempDir
	dataDir := filepath.Join(tempDir, "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatalf("Failed to create data dir: %v", err)
	}

	// Создаем тестовые данные inventory
	inventoryData := []byte(`all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: 192.168.1.1`)

	// Меняем рабочую директорию на tempDir
	originalWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	defer os.Chdir(originalWd)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change working directory: %v", err)
	}

	// Создаем поддиректорию для "../../data"
	parentDataDir := filepath.Join(tempDir, "..", "..", "data")
	if err := os.MkdirAll(parentDataDir, 0755); err != nil {
		t.Fatalf("Failed to create parent data dir: %v", err)
	}

	// Вызываем тестируемую функцию
	err = saveInventoryToDataDir(inventoryData)
	if err != nil {
		t.Fatalf("Failed to save inventory: %v", err)
	}

	// Проверяем, что файл был создан
	inventoryPath := filepath.Join(parentDataDir, "inventory.yml")
	if _, err := os.Stat(inventoryPath); os.IsNotExist(err) {
		t.Error("inventory.yml file was not created")
	}

	// Проверяем содержимое файла
	savedData, err := ioutil.ReadFile(inventoryPath)
	if err != nil {
		t.Fatalf("Failed to read inventory file: %v", err)
	}

	if string(savedData) != string(inventoryData) {
		t.Error("Saved data doesn't match original data")
	}
}

// TestFindAnsibleCfgExists тестирует функцию findAnsibleCfg с существующим файлом
func TestFindAnsibleCfgExists(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Создаем тестовый ansible.cfg файл
	ansibleCfgPath := filepath.Join(tempDir, "ansible.cfg")
	configData := []byte(`[defaults]
inventory = ./hosts`)
	if err := ioutil.WriteFile(ansibleCfgPath, configData, 0644); err != nil {
		t.Fatalf("Failed to create ansible.cfg file: %v", err)
	}

	// Вызываем тестируемую функцию
	resultPath, err := findAnsibleCfg(tempDir)
	if err != nil {
		t.Errorf("Expected success, got error: %v", err)
	}

	if resultPath != ansibleCfgPath {
		t.Errorf("Expected path '%s', got '%s'", ansibleCfgPath, resultPath)
	}
}

// TestFindAnsibleCfgNotExists тестирует функцию findAnsibleCfg с несуществующим файлом
func TestFindAnsibleCfgNotExists(t *testing.T) {
	// Создаем временную директорию для теста
	tempDir, err := ioutil.TempDir("", "ansible_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Вызываем тестируемую функцию
	_, err = findAnsibleCfg(tempDir)
	if err == nil {
		t.Error("Expected error, got success")
	}

	if !os.IsNotExist(err) {
		t.Errorf("Expected 'not exist' error, got: %v", err)
	}
}

// TestCreateProjectImportResponseSuccess тестирует функцию createProjectImportResponse с успешным результатом
func TestCreateProjectImportResponseSuccess(t *testing.T) {
	// Создаем тестовые данные
	config := &parser.AnsibleConfig{
		InventoryPath: "./hosts",
		RolesPath:     "roles",
		RemoteUser:    "testuser",
	}

	inventory := &models.Inventory{
		All: models.Group{
			Name: "all",
			Children: map[string]models.Group{
				"test_group": {
					Name: "test_group",
					Hosts: map[string]models.Host{
						"test_host": {
							Name:        "test_host",
							AnsibleHost: "192.168.1.1",
						},
					},
				},
			},
		},
	}

	result := &ProjectImportResult{
		Success:         true,
		Message:         "Processing successful",
		Config:          config,
		Inventory:       inventory,
		InventoryLoaded: true,
		FilesProcessed:  5,
		ProjectDir:      "/test/project",
		InventoryPath:   "/test/project/hosts",
	}

	// Вызываем тестируемую функцию
	response := createProjectImportResponse(result)

	// Проверяем результат
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("Response should indicate success")
	}

	if message, exists := response["message"]; !exists || message.(string) != "Processing successful and inventory loaded automatically" {
		t.Errorf("Expected message 'Processing successful and inventory loaded automatically', got '%s'", message)
	}

	data, exists := response["data"]
	if !exists {
		t.Error("Response should contain data")
	}

	dataMap := data.(map[string]interface{})
	if _, exists := dataMap["config"]; !exists {
		t.Error("Data should contain config")
	}

	if inventoryLoaded, exists := dataMap["inventory_loaded"]; !exists || !inventoryLoaded.(bool) {
		t.Error("Data should indicate inventory is loaded")
	}

	if _, exists := dataMap["inventory"]; !exists {
		t.Error("Data should contain inventory")
	}

	if filesProcessed, exists := dataMap["files_processed"]; !exists || filesProcessed.(int) != 5 {
		t.Error("Data should contain files_processed count")
	}

	if projectDir, exists := dataMap["project_dir"]; !exists || projectDir.(string) != "/test/project" {
		t.Error("Data should contain project_dir")
	}

	if inventoryPath, exists := dataMap["inventory_path"]; !exists || inventoryPath.(string) != "/test/project/hosts" {
		t.Error("Data should contain inventory_path")
	}

	if _, exists := response["error"]; exists {
		t.Error("Response should not contain error for successful result")
	}
}

// TestCreateProjectImportResponseError тестирует функцию createProjectImportResponse с ошибкой
func TestCreateProjectImportResponseError(t *testing.T) {
	// Создаем тестовые данные с ошибкой
	result := &ProjectImportResult{
		Success: false,
		Message: "Processing failed",
		Error:   "Failed to parse ansible.cfg",
	}

	// Вызываем тестируемую функцию
	response := createProjectImportResponse(result)

	// Проверяем результат
	if success, exists := response["success"]; !exists || success.(bool) {
		t.Error("Response should indicate failure")
	}

	if message, exists := response["message"]; !exists || message.(string) != "Processing failed" {
		t.Errorf("Expected message 'Processing failed', got '%s'", message)
	}

	if error, exists := response["error"]; !exists || error.(string) != "Failed to parse ansible.cfg" {
		t.Error("Response should contain error message")
	}

	data, exists := response["data"]
	if !exists {
		t.Error("Response should contain data")
	}

	dataMap := data.(map[string]interface{})
	if _, exists := dataMap["config"]; !exists {
		t.Error("Data should contain config")
	}

	if inventoryLoaded, exists := dataMap["inventory_loaded"]; !exists {
		t.Error("Data should contain inventory_loaded field")
	} else if inventoryLoaded.(bool) {
		t.Error("inventory_loaded should be false for error result")
	}

	if _, exists := dataMap["inventory"]; exists {
		t.Error("Data should not contain inventory for error result")
	}
}