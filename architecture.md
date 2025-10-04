# Архитектура Visual Inventory Editor

## Обзор

Программа состоит из двух основных компонентов:
1. **Backend** на Go для обработки YAML inventory и работы с Ansible Vault
2. **Frontend** на HTML/CSS/JS для визуального представления и редактирования

## Структура проекта

```
vs-inventory/
├── backend/
│   ├── main.go                 # Точка входа приложения
│   ├── api/
│   │   ├── handlers.go         # Обработчики HTTP запросов
│   │   └── routes.go           # Определение маршрутов API
│   ├── models/
│   │   ├── inventory.go        # Структуры данных для inventory
│   │   └── vault.go            # Структуры для работы с Vault
│   ├── services/
│   │   ├── parser.go           # Парсер YAML inventory
│   │   ├── vault.go            # Сервис для работы с Ansible Vault
│   │   └── inventory.go        # Бизнес-логика работы с inventory
│   └── utils/
│       └── helpers.go          # Вспомогательные функции
├── frontend/
│   ├── index.html              # Главная страница
│   ├── css/
│   │   └── style.css           # Стили интерфейса
│   ├── js/
│   │   ├── app.js              # Основная логика приложения
│   │   ├── api.js              # Функции для работы с API
│   │   ├── inventory.js        # Логика работы с inventory
│   │   └── vault.js            # Логика работы с секретами
│   └── assets/
│       └── icons/              # Иконки интерфейса
├── data/
│   └── inventory/              # Директория для хранения inventory файлов
├── docs/
│   └── README.md               # Документация
├── go.mod                      # Go модуль
├── go.sum                      # Зависимости Go
└── Makefile                    # Сборка и запуск приложения
```

## Backend архитектура

### API Эндпоинты

- `GET /api/inventory` - Получение текущего inventory
- `POST /api/inventory` - Сохранение inventory
- `POST /api/inventory/import` - Импорт inventory из YAML файла
- `GET /api/inventory/export` - Экспорт inventory в YAML
- `POST /api/vault/encrypt` - Шифрование значения с Ansible Vault
- `POST /api/vault/decrypt` - Дешифрование значения из Ansible Vault

### Модели данных

```go
type Inventory struct {
    All   Group `yaml:"all"`
    Groups map[string]Group `yaml:",inline"`
}

type Group struct {
    Hosts       map[string]Host `yaml:"hosts,omitempty"`
    Children    map[string]Group `yaml:"children,omitempty"`
    Vars        map[string]interface{} `yaml:"vars,omitempty"`
}

type Host struct {
    AnsibleHost string `yaml:"ansible_host,omitempty"`
    Vars        map[string]interface{} `yaml:",inline,omitempty"`
}
```

## Frontend архитектура

### Основные компоненты

1. **Inventory Viewer** - Визуальное представление дерева групп и хостов
2. **Property Editor** - Редактор свойств групп, хостов и переменных
3. **Secret Manager** - Интерфейс для работы с зашифрованными переменными
4. **Import/Export** - Формы для импорта и экспорта inventory

### Визуальное представление

- Древовидная структура для отображения иерархии групп
- Таблицы для отображения хостов и их переменных
- Формы для редактирования свойств
- Модальные окна для работы с секретами

## Безопасность

- Шифрование секретов с использованием Ansible Vault
- Валидация входных данных на стороне backend
- Защита от XSS атак на frontend

## Технологический стек

### Backend
- Go 1.19+
- Библиотека `gopkg.in/yaml.v3` для работы с YAML
- Библиотека `github.com/sosedoff/ansible-vault-go` для работы с Ansible Vault
- Стандартная библиотека `net/http` для HTTP сервера

### Frontend
- HTML5
- CSS3 с Flexbox/Grid
- Ванильный JavaScript (ES6+)
- Fetch API для взаимодействия с backend

## Диаграмма взаимодействия

```mermaid
graph TB
    A[Frontend UI] --> B[API Layer]
    B --> C[Inventory Service]
    B --> D[Vault Service]
    C --> E[YAML Parser]
    D --> F[Ansible Vault]
    C --> G[File System]
    
    subgraph "Backend"
        B
        C
        D
        E
        F
        G
    end
    
    subgraph "Frontend"
        A
    end
```

## Поток работы

1. Пользователь загружает YAML inventory через интерфейс
2. Frontend отправляет файл на backend (`/api/inventory/import`)
3. Backend парсит YAML и преобразует в структурированный формат
4. Frontend отображает inventory в виде интерактивного дерева
5. Пользователь редактирует данные через визуальный интерфейс
6. При сохранении frontend отправляет изменения на backend
7. Backend валидирует данные и сохраняет в формате YAML
8. При работе с секретами используется Ansible Vault для шифрования