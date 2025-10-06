# Импорт данных из example в data

## Описание

В этом модуле реализована функция для копирования данных из папки example в папку data. Это может быть полезно для первоначальной настройки проекта или для сброса данных к состоянию по умолчанию.

## Использование

### В коде

```go
package main

import (
    "fmt"
    "prototype/backend/api"
)

func main() {
    // Использование с путями по умолчанию
    err := api.InitExampleData()
    if err != nil {
        fmt.Printf("Ошибка: %v\n", err)
        return
    }
    fmt.Println("Данные успешно скопированы")
    
    err = api.CopyExampleToDataFunc("/path/to/data", "/path/to/example")
    if err != nil {
        fmt.Printf("Ошибка: %v\n", err)
        return
    }
    fmt.Println("Данные успешно скопированы")
}
```

### В тестах

Для тестирования функции используется TestDataImportWorkflow:

```bash
cd prototype/backend
go test ./api -v -run TestDataImportWorkflow
```

## Что копируется

Функция рекурсивно копирует все файлы и директории из папки `example/ansible-kube` в папку `prototype/data`. 

Перед копированием функция очищает папку data (удаляет все содержимое, но не саму папку).

## Структура файлов

- `data_import_test.go` - тесты функции импорта
- `data_import_utils.go` - реализация функции импорта
- `data_import_utils.md` - подробная документация

## Примечания

- Функция не вызывается автоматически при запуске сервера
- При копировании сохраняются права доступа к файлам
- Функция перезаписывает существующие файлы в папке назначения