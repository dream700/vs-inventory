package api

import (
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"prototype/backend/models"
	"prototype/backend/parser"
)

// ProjectImportResult содержит результат импорта проекта
type ProjectImportResult struct {
	Success         bool
	Message         string
	Error           string
	Config          *parser.AnsibleConfig
	Inventory       *models.Inventory
	InventoryLoaded bool
	FilesProcessed  int
	ProjectDir      string
	InventoryPath   string
}

// processAnsibleConfig обрабатывает ansible.cfg файл и загружает inventory
func processAnsibleConfig(configData []byte, basePath string) *ProjectImportResult {
	result := &ProjectImportResult{
		Success: true,
		Message: "Processing ansible configuration",
	}

	// Парсим ansible.cfg
	config, err := parser.ParseAnsibleConfig(configData)
	if err != nil {
		result.Success = false
		result.Error = "Failed to parse ansible.cfg: " + err.Error()
		return result
	}

	result.Config = config

	// Пытаемся загрузить inventory из пути, указанного в ansible.cfg
	if config.InventoryPath != "" {
		inventoryPath := config.InventoryPath
		if !filepath.IsAbs(inventoryPath) {
			inventoryPath = filepath.Join(basePath, inventoryPath)
			inventoryPath = filepath.Clean(inventoryPath)
		}

		if inventoryData, err := ioutil.ReadFile(inventoryPath); err == nil {
			inventoryDir := filepath.Dir(inventoryPath)
			inventory, err := parser.ParseInventoryWithBasePath(inventoryData, inventoryDir)
			if err == nil {
				result.InventoryLoaded = true
				result.Inventory = inventory
				result.InventoryPath = inventoryPath
				
				// Сохраняем inventory в директорию data
				// Получаем путь к директории backend/api
				currentDir, err := os.Getwd()
				if err == nil {
					// Определяем путь к папке data относительно текущей директории
					dataDir := filepath.Join(currentDir, "..", "..", "data")
					log.Printf("Создание папки data в: %s", dataDir)
					if err := os.MkdirAll(dataDir, 0755); err == nil {
						inventoryPath := filepath.Join(dataDir, "inventory.yml")
						log.Printf("Сохранение inventory в: %s", inventoryPath)
						ioutil.WriteFile(inventoryPath, inventoryData, 0644)
					} else {
						log.Printf("Ошибка создания папки data: %v", err)
					}
				} else {
					log.Printf("Ошибка получения текущей директории: %v", err)
				}
			} else {
				log.Printf("Failed to parse inventory from %s: %v", inventoryPath, err)
			}
		} else {
			log.Printf("Failed to read inventory file %s: %v", inventoryPath, err)
		}
	}

	return result
}

// saveInventoryToDataDir сохраняет inventory в директорию data
func saveInventoryToDataDir(inventoryData []byte) error {
	// Получаем путь к директории backend/api
	currentDir, err := os.Getwd()
	if err != nil {
		return err
	}
	
	// Определяем путь к папке data относительно текущей директории
	dataDir := filepath.Join(currentDir, "..", "..", "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}
	return ioutil.WriteFile(filepath.Join(dataDir, "inventory.yml"), inventoryData, 0644)
}

// findAnsibleCfg ищет ansible.cfg в указанной директории
func findAnsibleCfg(dir string) (string, error) {
	ansibleCfgPath := filepath.Join(dir, "ansible.cfg")
	if _, err := os.Stat(ansibleCfgPath); os.IsNotExist(err) {
		return "", err
	}
	return ansibleCfgPath, nil
}

// createProjectImportResponse создает стандартный ответ для импорта проекта
func createProjectImportResponse(result *ProjectImportResult) map[string]interface{} {
	responseData := map[string]interface{}{
		"config":           result.Config,
		"inventory_loaded": result.InventoryLoaded,
	}

	if result.InventoryLoaded {
		responseData["inventory"] = result.Inventory
	}

	if result.FilesProcessed > 0 {
		responseData["files_processed"] = result.FilesProcessed
	}

	if result.ProjectDir != "" {
		responseData["project_dir"] = result.ProjectDir
	}

	if result.InventoryPath != "" {
		responseData["inventory_path"] = result.InventoryPath
	}

	message := result.Message
	if result.InventoryLoaded {
		message += " and inventory loaded automatically"
	}

	response := map[string]interface{}{
		"success": result.Success,
		"message": message,
		"data":    responseData,
	}

	if !result.Success {
		response["error"] = result.Error
	}

	return response
}