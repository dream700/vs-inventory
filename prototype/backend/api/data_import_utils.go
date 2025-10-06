package api

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// isURL проверяет, является ли строка URL
func isURL(path string) bool {
	return strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://")
}

// downloadFile скачивает файл по URL и сохраняет его по указанному пути
func downloadFile(url, destPath string) error {
	// Создаем HTTP-запрос с таймаутом
	client := &http.Client{
		Timeout: 30 * time.Second, // 30 секунд таймаут
	}
	
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("ошибка при выполнении запроса к %s: %v", url, err)
	}
	defer resp.Body.Close()

	// Проверяем статус ответа
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("сервер вернул статус %d при скачивании файла с %s", resp.StatusCode, url)
	}

	// Проверяем, что ответ не пустой
	if resp.ContentLength == 0 {
		return fmt.Errorf("файл по URL %s пустой", url)
	}

	// Создаем директорию для файла, если она не существует
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("не удалось создать директорию для файла %s: %v", destPath, err)
	}

	// Создаем файл для записи
	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("не удалось создать файл %s: %v", destPath, err)
	}
	defer out.Close()

	// Копируем данные из ответа в файл
	bytesWritten, err := io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("ошибка при записи данных в файл %s: %v", destPath, err)
	}

	// Проверяем, что данные были записаны
	if bytesWritten == 0 {
		return fmt.Errorf("не удалось записать данные в файл %s", destPath)
	}

	return nil
}

// CopyExampleToDataFunc копирует данные из папки example в папку data
// Эта функция может быть вызвана извне тестов для инициализации данных
// Поддерживает как локальные пути, так и URL
func CopyExampleToDataFunc(dataDir, example string) error {
	// Очищаем папку data перед копированием
	if _, err := os.Stat(dataDir); err == nil {
		// Не удаляем папку, только очищаем содержимое
		files, err := os.ReadDir(dataDir)
		if err == nil {
			for _, file := range files {
				os.RemoveAll(filepath.Join(dataDir, file.Name()))
			}
		}
	}

	// Создаем папку data, если она не существует
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}

	// Проверяем, является ли example URL
	if isURL(example) {
		// Обработка URL - скачиваем файл и сохраняем в data
		// Извлекаем имя файла из URL
		parsedURL, err := url.Parse(example)
		if err != nil {
			return fmt.Errorf("неверный URL: %v", err)
		}

		// Получаем имя файла из пути URL
		fileName := filepath.Base(parsedURL.Path)
		if fileName == "." || fileName == "/" {
			fileName = "downloaded_file"
		}

		// Формируем путь для сохранения файла
		targetPath := filepath.Join(dataDir, fileName)

		// Скачиваем файл
		return downloadFile(example, targetPath)
	} else {
		// Обработка локального пути
		// Проверяем, что папка example существует
		if _, err := os.Stat(example); os.IsNotExist(err) {
			return err
		}

		// Рекурсивно копируем файлы из example в data
		err := filepath.Walk(example, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			// Вычисляем относительный путь от example
			relPath, err := filepath.Rel(example, path)
			if err != nil {
				return err
			}

			// Создаем целевой путь в папке data
			targetPath := filepath.Join(dataDir, relPath)

			// Если это директория, создаем ее в data
			if info.IsDir() {
				return os.MkdirAll(targetPath, info.Mode())
			}

			// Копируем файл
			return copyFile(path, targetPath, info.Mode())
		})

		return err
	}
}

// copyFile копирует файл из source в dest с указанными правами доступа
func copyFile(source, dest string, mode os.FileMode) error {
	// Открываем исходный файл для чтения
	srcFile, err := os.Open(source)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Создаем целевой файл
	dstFile, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	// Копируем содержимое
	_, err = io.Copy(dstFile, srcFile)
	return err
}

// InitExampleData инициализирует данные из примера в рабочую папку
// Эта функция может быть использована для первоначальной настройки проекта
func InitExampleData() error {
	return nil
}