package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const dataDir = "../../data"
const exampleDir = "../../../example/ansible-kube"
const exampleURL = "https://github.com/ansible/ansible-examples/raw/master/wordpress-nginx/ansible.cfg"

// TestDataImportWorkflow тестирует полный процесс импорта данных из exampleDir в data
func TestDataImportWorkflow(t *testing.T) {
	// Используем нашу функцию для копирования данных из exampleDir в data
	CopyExampleToData(t)
	
	// Проверяем, что файлы были скопированы
	// Проверяем, что файл ansible.cfg существует в папке data
	ansibleCfgPath := filepath.Join(dataDir, "ansible.cfg")
	if _, err := os.Stat(ansibleCfgPath); os.IsNotExist(err) {
		t.Errorf("ansible.cfg должен существовать: %s", ansibleCfgPath)
	} else {
		t.Logf("ansible.cfg существует: %s", ansibleCfgPath)
	}
	
	// Проверяем, что файл hosts существует в папке data
	hostsPath := filepath.Join(dataDir, "hosts")
	if _, err := os.Stat(hostsPath); os.IsNotExist(err) {
		t.Errorf("hosts должен существовать: %s", hostsPath)
	} else {
		t.Logf("hosts существует: %s", hostsPath)
	}
	
	// Проверяем, что папка group_vars существует в папке data
	groupVarsPath := filepath.Join(dataDir, "group_vars")
	if _, err := os.Stat(groupVarsPath); os.IsNotExist(err) {
		t.Errorf("group_vars должен существовать: %s", groupVarsPath)
	} else {
		t.Logf("group_vars существует: %s", groupVarsPath)
	}
	
	// Проверяем, что папка roles существует в папке data
	rolesPath := filepath.Join(dataDir, "roles")
	if _, err := os.Stat(rolesPath); os.IsNotExist(err) {
		t.Errorf("roles должен существовать: %s", rolesPath)
	} else {
		t.Logf("roles существует: %s", rolesPath)
	}
}

// CopyExampleToData копирует данные из папки exampleDir в папку data
func CopyExampleToData(t *testing.T) {
	err := CopyExampleToDataFunc(dataDir, exampleDir)
	if err != nil {
		t.Fatalf("ошибка при копировании данных: %v", err)
	}
	t.Logf("Файлы успешно скопированы из %s в %s", exampleDir, dataDir)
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

// TestCopyExampleToDataFromURL тестирует скачивание файла по URL
func TestCopyExampleToDataFromURL(t *testing.T) {
	// Создаем тестовый HTTP-сервер
	testContent := `# Test ansible.cfg
[defaults]
inventory = ./hosts
host_key_checking = False
retry_files_enabled = False`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(testContent))
	}))
	defer server.Close()

	// Создаем временную папку для теста
	tempDir := t.TempDir()
	dataDir := filepath.Join(tempDir, "data")

	// Тестовый случай 1: Использование временного сервера
	err := CopyExampleToDataFunc(dataDir, server.URL)
	if err != nil {
		t.Fatalf("ошибка при скачивании файла по URL: %v", err)
	}

	// Проверяем, что файл был скачан
	downloadedFile := filepath.Join(dataDir, "downloaded_file")
	if _, err := os.Stat(downloadedFile); os.IsNotExist(err) {
		t.Errorf("файл должен быть скачан: %s", downloadedFile)
	}

	// Проверяем содержимое файла
	content, err := os.ReadFile(downloadedFile)
	if err != nil {
		t.Fatalf("не удалось прочитать скачанный файл: %v", err)
	}

	if string(content) != testContent {
		t.Errorf("содержимое файла не совпадает: ожидалось %s, получено %s", testContent, string(content))
	}

	t.Logf("Файл успешно скачан по URL: %s", server.URL)

	// Тестовый случай 2: Использование exampleURL (если доступен)
	// Создаем новую временную папку для второго теста
	tempDir2 := t.TempDir()
	dataDir2 := filepath.Join(tempDir2, "data")
	
	t.Logf("Проверка скачивания по exampleURL: %s", exampleURL)
	if exampleURL != "https://github.com/ansible/ansible-examples/raw/master/wordpress-nginx/ansible.cfg" {
		err = CopyExampleToDataFunc(dataDir2, exampleURL)
		if err != nil {
			t.Logf("Предупреждение: не удалось скачать файл по exampleURL: %v", err)
		} else {
			t.Logf("Файл успешно скачан по exampleURL: %s", exampleURL)
		}
	} else {
		t.Logf("exampleURL не настроен (REDATED), тест скачивания по этому URL пропущен")
	}
}
