package api

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"prototype/backend/parser"
	"strings"
)

// UnifiedProjectHandler обрабатывает импорт проектов как из директорий, так и через загрузку файлов
func UnifiedProjectHandler(w http.ResponseWriter, r *http.Request) {
	// Устанавливаем CORS заголовки
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Обрабатываем preflight запросы
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Разрешаем только POST запросы
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var result *ProjectImportResult

	// Проверяем, это импорт из директории или загрузка файлов
	if projectDir := r.FormValue("project_dir"); projectDir != "" {
		// Импорт из директории на сервере
		result = importFromDirectory(projectDir)
	} else {
		// Загрузка файлов через multipart form
		result = importFromUploadedFiles(r)
	}

	// Сохраняем конфигурацию глобально
	if result.Success && result.Config != nil {
		ansibleConfig = result.Config
	}

	// Создаем и отправляем ответ
	response := createProjectImportResponse(result)
	jsonData, err := json.Marshal(response)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		http.Error(w, "Failed to marshal response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	statusCode := http.StatusOK
	if !result.Success {
		statusCode = http.StatusBadRequest
	}

	w.WriteHeader(statusCode)
	w.Write(jsonData)
}

// importFromDirectory импортирует проект из указанной директории
func importFromDirectory(projectDir string) *ProjectImportResult {
	result := &ProjectImportResult{
		Success:    true,
		Message:    "Importing project from directory",
		ProjectDir: projectDir,
	}

	// Разрешаем путь директории проекта
	if !filepath.IsAbs(projectDir) {
		cwd, err := os.Getwd()
		if err != nil {
			result.Success = false
			result.Error = "Failed to resolve project directory: " + err.Error()
			return result
		}
		projectDir = filepath.Join(cwd, projectDir)
		projectDir = filepath.Clean(projectDir)
		log.Printf("Resolved project directory to: %s", projectDir)
	}

	// Проверяем существование директории
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		result.Success = false
		result.Error = "Project directory does not exist: " + projectDir
		return result
	}

	// Ищем ansible.cfg
	ansibleCfgPath, err := findAnsibleCfg(projectDir)
	if err != nil {
		result.Success = false
		result.Error = "Failed to find ansible.cfg in project directory: " + err.Error()
		return result
	}

	// Читаем ansible.cfg
	configData, err := ioutil.ReadFile(ansibleCfgPath)
	if err != nil {
		result.Success = false
		result.Error = "Failed to read ansible.cfg: " + err.Error()
		return result
	}

	// Обрабатываем конфигурацию
	configResult := processAnsibleConfig(configData, projectDir)
	if !configResult.Success {
		return configResult
	}

	// Объединяем результаты
	result.Config = configResult.Config
	result.InventoryLoaded = configResult.InventoryLoaded
	result.Inventory = configResult.Inventory
	result.InventoryPath = configResult.InventoryPath
	result.Message = "Project imported successfully"

	return result
}

// importFromUploadedFiles импортирует проект из загруженных файлов
func importFromUploadedFiles(r *http.Request) *ProjectImportResult {
	result := &ProjectImportResult{
		Success: true,
		Message: "Processing uploaded files",
	}

	// Парсим multipart form с увеличенным лимитом памяти
	err := r.ParseMultipartForm(100 << 20) // 100MB
	if err != nil {
		result.Success = false
		result.Error = "Failed to parse multipart form: " + err.Error()
		return result
	}

	// Создаем временную директорию для загруженных файлов
	tempDir, err := ioutil.TempDir("", "ansible-project-*")
	if err != nil {
		result.Success = false
		result.Error = "Failed to create temporary directory: " + err.Error()
		return result
	}
	defer os.RemoveAll(tempDir) // Очищаем после завершения

	// Обрабатываем загруженные файлы
	files := r.MultipartForm.File["files"]
	filesProcessed := 0
	var ansibleCfgPath string
	var inventoryFiles []string

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			log.Printf("Failed to open uploaded file %s: %v", fileHeader.Filename, err)
			continue
		}

		// Создаем полный путь для файла с сохранением структуры
		// В multipart.FileHeader нет поля WebkitRelativePath на стороне сервера
		// Используем Filename как есть
		filePath := fileHeader.Filename
		fullPath := filepath.Join(tempDir, filePath)
		
		// Создаем структуру директорий при необходимости
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			log.Printf("Failed to create directory for %s: %v", filePath, err)
			file.Close()
			continue
		}

		// Читаем и записываем файл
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
		
		// Отслеживаем важные файлы
		if filePath == "ansible.cfg" {
			ansibleCfgPath = fullPath
		} else if strings.Contains(filePath, "hosts") ||
		          strings.Contains(filePath, "inventory") ||
		          strings.HasSuffix(filePath, ".yml") ||
		          strings.HasSuffix(filePath, ".yaml") {
			// Проверяем, является ли файл inventory
			if !strings.Contains(filePath, "group_vars") &&
			   !strings.Contains(filePath, "host_vars") &&
			   !strings.Contains(filePath, "roles") {
				inventoryFiles = append(inventoryFiles, fullPath)
			}
		}
		
		log.Printf("Processed file: %s", filePath)
	}

	result.FilesProcessed = filesProcessed

	// Проверяем наличие ansible.cfg
	if ansibleCfgPath == "" {
		result.Success = false
		result.Error = "No ansible.cfg found in uploaded files"
		return result
	}

	// Читаем ansible.cfg
	configData, err := ioutil.ReadFile(ansibleCfgPath)
	if err != nil {
		result.Success = false
		result.Error = "Failed to read ansible.cfg from uploaded files: " + err.Error()
		return result
	}

	// Обрабатываем конфигурацию
	configResult := processAnsibleConfig(configData, tempDir)
	if !configResult.Success {
		return configResult
	}

	// Если основной inventory не загрузился, пробуем альтернативные файлы
	if !configResult.InventoryLoaded && len(inventoryFiles) > 0 {
		log.Printf("Trying alternative inventory files: %v", inventoryFiles)
		for _, altInvPath := range inventoryFiles {
			if inventoryData, err := ioutil.ReadFile(altInvPath); err == nil {
				inventoryDir := filepath.Dir(altInvPath)
				inventory, err := parser.ParseInventoryWithBasePath(inventoryData, inventoryDir)
				if err == nil {
					configResult.InventoryLoaded = true
					configResult.Inventory = inventory
					configResult.InventoryPath = altInvPath
					log.Printf("Successfully loaded inventory from alternative path: %s", altInvPath)
					
					// Сохраняем inventory в директорию data
					saveInventoryToDataDir(inventoryData)
					break
				}
			}
		}
	}

	// Объединяем результаты
	result.Config = configResult.Config
	result.InventoryLoaded = configResult.InventoryLoaded
	result.Inventory = configResult.Inventory
	result.InventoryPath = configResult.InventoryPath
	result.Message = "Project uploaded successfully"

	return result
}