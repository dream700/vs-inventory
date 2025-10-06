# Утилиты импорта данных

Этот файл содержит функции для копирования данных из папки example в папку data.

## Функции

### CopyExampleToDataFunc(dataDir, example string) error

Копирует данные из папки example в папку data.

**Параметры:**
- `dataDir` - путь к папке назначения (куда копировать)
- `example` - путь к папке источника (откуда копировать)

**Возвращает:**
- `error` - ошибка, если она возникла

**Описание:**
Функция рекурсивно копирует все файлы и директории из папки example в папку data. 
Перед копированием функция очищает папку data (удаляет все содержимое, но не саму папку).

### InitExampleData() error

Инициализирует данные из примера в рабочую папку.

**Возвращает:**
- `error` - ошибка, если она возникла

**Описание:**
Функция является удобной оберткой для CopyExampleToDataFunc с заранее определенными путями:
- Папка источника: `../../../example/ansible-kube`
- Папка назначения: `../../data`

Эта функция может быть использована для первоначальной настройки проекта.
Она не вызывается автоматически при запуске сервера, но может быть вызвана по необходимости.

### copyFile(source, dest string, mode os.FileMode) error

Копирует файл из source в dest с указанными правами доступа.

**Параметры:**
- `source` - путь к исходному файлу
- `dest` - путь к целевому файлу
- `mode` - права доступа для файла

**Возвращает:**
- `error` - ошибка, если она возникла

**Описание:**
Внутренняя функция для копирования одного файла.

## Пример использования

```go
package main

import (
    "fmt"
    "prototype/backend/api"
)

func main() {
    // Использование InitExampleData с путями по умолчанию
    err := api.InitExampleData()
    if err != nil {
        fmt.Printf("Ошибка инициализации данных: %v\n", err)
        return
    }
    fmt.Println("Данные успешно инициализированы")
    
    // Использование CopyExampleToDataFunc с自定义 путями
    err = api.CopyExampleToDataFunc("/path/to/data", "/path/to/example")
    if err != nil {
        fmt.Printf("Ошибка копирования данных: %v\n", err)
        return
    }
    fmt.Println("Данные успешно скопированы")
}
```

## Тестирование

Для тестирования функции используется TestDataImportWorkflow в файле data_import_test.go:

```bash
cd prototype/backend
go test ./api -v -run TestDataImportWorkflow