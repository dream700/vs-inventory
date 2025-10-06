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

const dataDir = "../../data"
const example = "../../../example/ansible-kube"

// TestDataImportWorkflow тестирует полный процесс импорта данных из example в data
func TestDataImportWorkflow(t *testing.T) {
	// Очищаем папку data перед тестом
	if _, err := os.Stat(dataDir); err == nil {
		os.RemoveAll(dataDir)
	}

	// Создаем запрос для импорта проекта из директории example
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	// Добавляем путь к директории проекта
	projectDirField, err := writer.CreateFormField("project_dir")
	if err != nil {
		t.Fatal(err)
	}
	// Используем абсолютный путь к директории example
	projectDirField.Write([]byte(example))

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
		t.Errorf("Ответ сервера: %s", rr.Body.String())
	}

	// Проверяем, что ответ указывает на успех
	if success, exists := response["success"]; !exists || !success.(bool) {
		t.Error("ответ не указывает на успех")
		t.Errorf("Ответ сервера: %+v", response)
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

	if projectDir != example {
		t.Errorf("project_dir должен быть %s, получено: %v", example, projectDir)
	}

	// Проверяем, что inventory был загружен
	inventoryLoaded, exists := dataMap["inventory_loaded"]
	if !exists || !inventoryLoaded.(bool) {
		t.Error("inventory должен быть загружен")
	}

	// Проверяем, что файл был создан в папке data
	inventoryPath := filepath.Join(dataDir, "inventory.yml")
	if _, err := os.Stat(inventoryPath); os.IsNotExist(err) {
		t.Error("inventory.yml не был создан в папке data")
	}

	// Проверяем содержимое файла
	inventoryData, err := os.ReadFile(inventoryPath)
	if err != nil {
		t.Errorf("не удалось прочитать inventory.yml: %v", err)
	}

	if len(inventoryData) == 0 {
		t.Error("inventory.yml не должен быть пустым")
	}

	// Проверяем, что inventory содержит ожидаемую структуру
	var inventory map[string]interface{}
	if err := json.Unmarshal(inventoryData, &inventory); err == nil {
		// Если это JSON, проверяем структуру
		if _, exists := inventory["all"]; !exists {
			t.Error("inventory должен содержать ключ 'all'")
		}
	}
}

// TestDataCleanupAfterTests тестирует очистку папки data после тестов
func TestDataCleanupAfterTests(t *testing.T) {
	// Создаем тестовые файлы в папке data
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatalf("не удалось создать папку data: %v", err)
	}

	testFile := filepath.Join(dataDir, "test.txt")
	testContent := []byte("test content")
	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatalf("не удалось создать тестовый файл: %v", err)
	}

	// Проверяем, что файл существует
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("тестовый файл должен существовать")
	}

	// Имитируем очистку (в реальном сценарии это будет делаться после тестов)
	err := os.RemoveAll(dataDir)
	if err != nil {
		t.Errorf("не удалось очистить папку data: %v", err)
	}

	// Проверяем, что папка удалена
	if _, err := os.Stat(dataDir); err == nil {
		t.Error("папка data должна быть удалена после очистки")
	}
}

// TestDataAccessFromFrontend тестирует доступ к данным из frontend
func TestDataAccessFromFrontend(t *testing.T) {
	// Создаем тестовый inventory в папке data
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatalf("не удалось создать папку data: %v", err)
	}

	inventoryPath := filepath.Join(dataDir, "inventory.yml")
	inventoryContent := `all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: 192.168.1.100
      vars:
        test_var: test_value`

	if err := os.WriteFile(inventoryPath, []byte(inventoryContent), 0644); err != nil {
		t.Fatalf("не удалось создать inventory.yml: %v", err)
	}

	// Создаем запрос для получения inventory
	req, err := http.NewRequest("GET", "/api/inventory", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(InventoryHandler)

	// Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// Проверяем статус код
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("обработчик вернул неверный статус код: получил %v, ожидал %v", status, http.StatusOK)
		t.Errorf("Ответ сервера: %s", rr.Body.String())
	}

	// Парсим ответ
	var inventory map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &inventory); err != nil {
		t.Errorf("обработчик вернул невалидный JSON: %v", err)
		t.Errorf("Ответ сервера: %s", rr.Body.String())
	}

	// Проверяем структуру inventory
	if _, exists := inventory["all"]; !exists {
		t.Error("inventory должен содержать ключ 'all'")
	}

	all := inventory["all"].(map[string]interface{})
	if children, exists := all["children"]; !exists {
		t.Error("inventory должен содержать children")
	} else {
		childrenMap := children.(map[string]interface{})
		if _, exists := childrenMap["test_group"]; !exists {
			t.Error("inventory должен содержать test_group")
		}
	}
}
