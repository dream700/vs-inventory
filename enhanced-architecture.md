# Расширенная архитектура Visual Inventory Editor

## Обзор

На основе анализа реального inventory файла из Kubernetes проекта были выявлены дополнительные требования, которые значительно расширяют функциональность редактора.

## Дополнительные требования из примера

1. **Вложенные группы** - Поддержка многоуровневой иерархии групп (pub_kube → pub_vz_kube → pub_vz_kube_etcd)
2. **Внешние переменные** - Поддержка файлов group_vars и host_vars
3. **Наследование переменных** - Переменные могут наследоваться от родительских групп
4. **Jinja2 шаблоны** - Поддержка переменных с шаблонами `{{ ansible_facts['default_ipv4']['address'] }}`
5. **Комплексные структуры** - Поддержка списков, словарей и вложенных структур

## Расширенная структура проекта

```
vs-inventory/
├── backend/
│   ├── main.go                     # Точка входа приложения
│   ├── api/
│   │   ├── handlers.go             # Обработчики HTTP запросов
│   │   ├── routes.go               # Определение маршрутов API
│   │   └── middleware.go           # Middleware для CORS, логирования
│   ├── models/
│   │   ├── inventory.go            # Расширенные структуры данных
│   │   ├── vault.go                # Структуры для работы с Vault
│   │   └── variables.go            # Модели для переменных
│   ├── services/
│   │   ├── parser.go               # Улучшенный парсер YAML
│   │   ├── vault.go                # Сервис для работы с Ansible Vault
│   │   ├── inventory.go            # Бизнес-логика работы с inventory
│   │   ├── variables.go            # Управление переменными
│   │   └── inheritance.go          # Логика наследования переменных
│   ├── utils/
│   │   ├── helpers.go              # Вспомогательные функции
│   │   └── jinja.go                # Базовый парсер Jinja2 шаблонов
│   └── config/
│       └── config.go               # Конфигурация приложения
├── frontend/
│   ├── index.html                  # Главная страница
│   ├── css/
│   │   ├── style.css               # Основные стили
│   │   ├── tree.css                # Стили для дерева
│   │   └── forms.css               # Стили для форм
│   ├── js/
│   │   ├── app.js                  # Основная логика приложения
│   │   ├── api.js                  # Функции для работы с API
│   │   ├── inventory.js            # Логика работы с inventory
│   │   ├── variables.js            # Управление переменными
│   │   ├── tree.js                 # Компонент дерева
│   │   └── vault.js                # Логика работы с секретами
│   └── assets/
│       └── icons/                  # Иконки интерфейса
├── data/
│   ├── inventory/                  # Директория для inventory файлов
│   ├── group_vars/                 # Директория для group_vars
│   └── host_vars/                  # Директория для host_vars
├── docs/
│   ├── README.md                   # Документация
│   ├── architecture.md             # Архитектура
│   └── api.md                      # API документация
├── examples/
│   └── sample-inventory/           # Примеры inventory
├── go.mod                          # Go модуль
├── go.sum                          # Зависимости Go
└── Makefile                        # Сборка и запуск приложения
```

## Расширенные модели данных

### Inventory структура

```go
type Inventory struct {
    All    Group                    `yaml:"all" json:"all"`
    Groups map[string]Group         `yaml:",inline" json:"groups,omitempty"`
}

type Group struct {
    Name        string              `json:"name"`
    Hosts       map[string]Host     `yaml:"hosts,omitempty" json:"hosts,omitempty"`
    Children    map[string]Group    `yaml:"children,omitempty" json:"children,omitempty"`
    Vars        map[string]interface{} `yaml:"vars,omitempty" json:"vars,omitempty"`
    Parent      *Group              `json:"-"` // Ссылка на родительскую группу
    Path        []string            `json:"path"` // Путь в иерархии
}

type Host struct {
    Name        string              `json:"name"`
    Group       string              `json:"group"`
    AnsibleHost string              `yaml:"ansible_host,omitempty" json:"ansible_host,omitempty"`
    AnsibleUser string              `yaml:"ansible_user,omitempty" json:"ansible_user,omitempty"`
    AnsiblePort int                 `yaml:"ansible_port,omitempty" json:"ansible_port,omitempty"`
    Vars        map[string]interface{} `yaml:",inline,omitempty" json:"vars,omitempty"`
}

type VariableFile struct {
    Path        string                     `json:"path"`
    Type        string                     `json:"type"` // "group_vars" или "host_vars"
    Name        string                     `json:"name"`
    Vars        map[string]interface{}     `json:"vars"`
    IsEncrypted map[string]bool            `json:"isEncrypted"`
}
```

## Расширенные API эндпоинты

### Управление inventory

- `GET /api/inventory` - Получение полного inventory с переменными
- `POST /api/inventory` - Сохранение inventory
- `POST /api/inventory/import` - Импорт inventory из YAML файла
- `GET /api/inventory/export` - Экспорт inventory в YAML
- `GET /api/inventory/tree` - Получение структуры дерева групп

### Управление переменными

- `GET /api/variables/groups` - Получение списка group_vars файлов
- `GET /api/variables/groups/{name}` - Получение переменных группы
- `POST /api/variables/groups/{name}` - Сохранение переменных группы
- `GET /api/variables/hosts` - Получение списка host_vars файлов
- `GET /api/variables/hosts/{name}` - Получение переменных хоста
- `POST /api/variables/hosts/{name}` - Сохранение переменных хоста

### Управление структурой

- `POST /api/groups` - Создание новой группы
- `PUT /api/groups/{name}` - Обновление группы
- `DELETE /api/groups/{name}` - Удаление группы
- `POST /api/hosts` - Создание нового хоста
- `PUT /api/hosts/{name}` - Обновление хоста
- `DELETE /api/hosts/{name}` - Удаление хоста

### Работа с секретами

- `POST /api/vault/encrypt` - Шифрование значения
- `POST /api/vault/decrypt` - Дешифрование значения
- `POST /api/vault/status` - Проверка статуса Vault

### Анализ и валидация

- `POST /api/inventory/validate` - Валидация inventory
- `GET /api/inventory/resolve/{host}` - Разрешение всех переменных для хоста
- `GET /api/inventory/inheritance/{group}` - Анализ наследования переменных

## Frontend компоненты

### Дерево inventory

```javascript
class InventoryTree {
    constructor(container)
    render(inventory)
    expandNode(path)
    collapseNode(path)
    selectNode(path)
    addGroup(parentPath, name)
    addHost(groupPath, name)
    removeNode(path)
    moveNode(fromPath, toPath)
}
```

### Редактор переменных

```javascript
class VariableEditor {
    constructor(container)
    loadVariables(target, type) // target: имя группы/хоста, type: "group" или "host"
    saveVariables()
    addVariable(name, value, isSecret)
    removeVariable(name)
    markAsSecret(name)
    resolveInheritance(path)
}
```

### Менеджер секретов

```javascript
class VaultManager {
    constructor()
    encryptValue(value, password)
    decryptValue(encrypted, password)
    showPasswordDialog()
    cachePassword(password)
    clearPassword()
}
```

## Особенности реализации

### Работа с вложенными группами

1. **Рекурсивный парсер** - Обработка вложенных структур любой глубины
2. **Построение пути** - Формирование пути для каждого элемента (pub_kube.pub_vz_kube.pub_vz_kube_etcd)
3. **Наследование** - Корректное наследование переменных от родительских групп
4. **Визуализация** - Отображение иерархии в виде дерева с возможностью сворачивания

### Работа с внешними переменными

1. **Автообнаружение** - Сканирование директорий group_vars и host_vars
2. **Связывание** - Установление связей между inventory и внешними файлами
3. **Редактирование** - Отдельный интерфейс для редактирования внешних переменных
4. **Валидация** - Проверка целостности связей

### Поддержка Jinja2 шаблонов

1. **Базовый парсер** - Распознавание простых шаблонов
2. **Подсветка синтаксиса** - Визуальное выделение шаблонов в редакторе
3. **Предпросмотр** - Возможность предпросмотра разрешенных переменных
4. **Валидация** - Проверка корректности синтаксиса шаблонов

## Диаграмма взаимодействия

```mermaid
graph TB
    A[Frontend UI] --> B[API Layer]
    B --> C[Inventory Service]
    B --> D[Variables Service]
    B --> E[Vault Service]
    C --> F[YAML Parser]
    D --> G[Variable Files]
    E --> H[Ansible Vault]
    C --> I[Inheritance Engine]
    F --> J[File System]
    G --> J
    I --> K[Jinja2 Parser]
    
    subgraph "Backend"
        B
        C
        D
        E
        F
        G
        H
        I
        K
    end
    
    subgraph "File System"
        J
    end
    
    subgraph "Frontend"
        A
    end
```

## Поток работы с расширенным функционалом

1. **Загрузка проекта**
   - Сканирование директории inventory
   - Парсинг основного inventory файла
   - Обнаружение и загрузка group_vars/host_vars
   - Построение полной модели данных

2. **Редактирование структуры**
   - Визуальное редактирование дерева групп
   - Добавление/удаление хостов
   - Изменение иерархии групп

3. **Работа с переменными**
   - Редактирование переменных групп/хостов
   - Управление внешними файлами переменных
   - Анализ наследования

4. **Работа с секретами**
   - Шифрование/дешифрование через Vault
   - Управление паролями
   - Визуальная индикация секретов

5. **Экспорт проекта**
   - Сохранение основного inventory
   - Сохранение group_vars/host_vars
   - Генерация YAML файлов

## Критерии успеха для расширенной версии

1. ✅ Поддержка многоуровневых вложенных групп
2. ✅ Работа с внешними файлами переменных
3. ✅ Корректное наследование переменных
4. ✅ Базовая поддержка Jinja2 шаблонов
5. ✅ Интуитивный интерфейс для сложных структур
6. ✅ Безопасная работа с секретами
7. ✅ Валидация и анализ inventory