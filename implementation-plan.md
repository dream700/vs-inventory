# План реализации Visual Inventory Editor

## Этап 1: Настройка проекта и базовая структура

### 1.1 Создание структуры проекта
- Инициализация Go модуля: `go mod init vs-inventory`
- Создание директорий согласно архитектуре
- Настройка базового Makefile для сборки и запуска

### 1.2 Базовый HTTP сервер
- Создание простого HTTP сервера на Go
- Настройка статических файлов для frontend
- Базовая маршрутизация

## Этап 2: Backend разработка

### 2.1 Модели данных
```go
// models/inventory.go
type Inventory struct {
    All   Group                   `yaml:"all"`
    Groups map[string]Group       `yaml:",inline"`
}

type Group struct {
    Hosts    map[string]Host      `yaml:"hosts,omitempty"`
    Children map[string]Group     `yaml:"children,omitempty"`
    Vars     map[string]interface{} `yaml:"vars,omitempty"`
}

type Host struct {
    AnsibleHost string             `yaml:"ansible_host,omitempty"`
    AnsibleUser string             `yaml:"ansible_user,omitempty"`
    AnsiblePort int                `yaml:"ansible_port,omitempty"`
    Vars        map[string]interface{} `yaml:",inline,omitempty"`
}

type SecretVariable struct {
    Name        string `json:"name"`
    Value       string `json:"value"`
    IsEncrypted bool   `json:"isEncrypted"`
}
```

### 2.2 Парсер YAML
- Реализация функций парсинга YAML в структуры Go
- Обработка ошибок парсинга
- Валидация структуры inventory

### 2.3 Работа с Ansible Vault
- Интеграция с библиотекой для работы с Ansible Vault
- Функции шифрования/дешифрования переменных
- Управление паролем для Vault

### 2.4 API эндпоинты
```go
// api/handlers.go
func GetInventory(w http.ResponseWriter, r *http.Request)
func SaveInventory(w http.ResponseWriter, r *http.Request)
func ImportInventory(w http.ResponseWriter, r *http.Request)
func ExportInventory(w http.ResponseWriter, r *http.Request)
func EncryptSecret(w http.ResponseWriter, r *http.Request)
func DecryptSecret(w http.ResponseWriter, r *http.Request)
```

## Этап 3: Frontend разработка

### 3.1 Базовая HTML структура
```html
<!-- frontend/index.html -->
<!DOCTYPE html>
<html>
<head>
    <title>Visual Inventory Editor</title>
    <link rel="stylesheet" href="css/style.css">
</head>
<body>
    <header>
        <h1>Ansible Inventory Editor</h1>
        <div class="toolbar">
            <button id="import-btn">Import</button>
            <button id="export-btn">Export</button>
            <button id="save-btn">Save</button>
        </div>
    </header>
    
    <main>
        <div class="sidebar">
            <div id="inventory-tree"></div>
        </div>
        <div class="content">
            <div id="property-editor"></div>
        </div>
    </main>
    
    <div id="modal" class="modal">
        <div class="modal-content"></div>
    </div>
    
    <script src="js/api.js"></script>
    <script src="js/inventory.js"></script>
    <script src="js/vault.js"></script>
    <script src="js/app.js"></script>
</body>
</html>
```

### 3.2 CSS стили
- Адаптивный дизайн с использованием Flexbox
- Стили для дерева inventory
- Стили для форм редактирования
- Модальные окна для работы с секретами

### 3.3 JavaScript модули

#### api.js - взаимодействие с backend
```javascript
class ApiClient {
    async getInventory()
    async saveInventory(inventory)
    async importInventory(file)
    async exportInventory()
    async encryptSecret(value)
    async decryptSecret(encryptedValue)
}
```

#### inventory.js - работа с данными inventory
```javascript
class InventoryManager {
    loadInventory()
    saveInventory()
    addGroup(name)
    addHost(groupName, hostName)
    removeGroup(name)
    removeHost(groupName, hostName)
    updateHost(groupName, hostName, data)
    updateGroup(name, data)
}
```

#### vault.js - управление секретами
```javascript
class VaultManager {
    async encryptSecret(value)
    async decryptSecret(encryptedValue)
    markVariableAsSecret(variableName)
    unmarkVariableAsSecret(variableName)
}
```

#### app.js - основная логика приложения
```javascript
class App {
    constructor()
    init()
    setupEventListeners()
    renderInventoryTree()
    renderPropertyEditor()
    handleImport()
    handleExport()
    handleSave()
}
```

## Этап 4: Визуальные компоненты

### 4.1 Дерево inventory
- Рекурсивный рендеринг групп и хостов
- Интерактивное развертывание/свертывание
- Контекстное меню для добавления/удаления элементов
- Drag & Drop для перемещения хостов между группами

### 4.2 Редактор свойств
- Динамические формы в зависимости от выбранного элемента
- Валидация вводимых данных
- Маркировка секретных переменных
- Редактор переменных с поддержкой различных типов данных

### 4.3 Менеджер секретов
- Модальное окно для работы с секретами
- Поле для ввода пароля Vault
- Визуальная индикация зашифрованных переменных
- Возможность просмотра/редактирования секретов

## Этап 5: Интеграция и тестирование

### 5.1 Интеграция frontend с backend
- Настройка CORS для локальной разработки
- Обработка ошибок API
- Индикаторы загрузки

### 5.2 Тестирование
- Тестирование парсинга различных форматов YAML
- Тестирование шифрования/дешифрования секретов
- Тестирование UI на различных устройствах
- Нагрузочное тестирование для больших inventory

## Этап 6: Документация и развертывание

### 6.1 Документация
- Инструкция по установке и запуску
- Описание API
- Руководство пользователя

### 6.2 Развертывание
- Сборка приложения в один бинарный файл
- Создание Docker образа (опционально)
- Инструкция по развертыванию

## Технические требования

### Требования к окружению
- Go 1.19+
- Современный веб-браузер с поддержкой ES6+

### Зависимости Go
```
require (
    gopkg.in/yaml.v3 v3.0.1
    github.com/gorilla/mux v1.8.0
    github.com/sosedoff/ansible-vault-go v1.0.0
)
```

### Структура YAML inventory для поддержки
```yaml
all:
  children:
    webservers:
      hosts:
        web1.example.com:
          ansible_host: 192.168.1.10
          ansible_user: admin
          http_port: 80
          max_clients: 200
        web2.example.com:
          ansible_host: 192.168.1.11
          ansible_user: admin
          http_port: 80
          max_clients: 150
      vars:
        http_port: 80
        max_clients: 200
    databases:
      hosts:
        db1.example.com:
          ansible_host: 192.168.1.20
          ansible_user: dbadmin
          mysql_port: 3306
          db_password: !vault |
            $ANSIBLE_VAULT;1.1;AES256
            663864396931623364646262313...
      vars:
        mysql_port: 3306
  vars:
    ntp_server: pool.ntp.org
    environment: production
```

## Критерии успеха

1. ✅ Успешный парсинг и отображение стандартного YAML inventory
2. ✅ Визуальное редактирование всех элементов inventory
3. ✅ Безопасная работа с секретами через Ansible Vault
4. ✅ Импорт/экспорт inventory в формате YAML
5. ✅ Интуитивный пользовательский интерфейс
6. ✅ Стабильная работа без ошибок