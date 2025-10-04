# Расширенный план реализации Visual Inventory Editor

## Этап 1: Настройка проекта и базовая структура

### 1.1 Создание структуры проекта
- Инициализация Go модуля: `go mod init vs-inventory`
- Создание расширенной директории структуры согласно enhanced-architecture.md
- Настройка Makefile для сборки, запуска и тестирования
- Создание базовых конфигурационных файлов

### 1.2 Базовый HTTP сервер
- Создание HTTP сервера на Go с поддержкой статических файлов
- Настройка middleware для CORS и логирования
- Базовая маршрутизация с использованием gorilla/mux

## Этап 2: Backend разработка - базовый функционал

### 2.1 Расширенные модели данных
```go
// models/inventory.go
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

### 2.2 Улучшенный парсер YAML
- Рекурсивный парсер для вложенных групп
- Построение иерархии и путей для элементов
- Обработка внешних файлов переменных
- Валидация структуры inventory

### 2.3 Работа с Ansible Vault
- Интеграция с библиотекой для работы с Ansible Vault
- Функции шифрования/дешифрования переменных
- Управление паролем для Vault
- Поддержка различных форматов шифрования

## Этап 3: Backend разработка - расширенный функционал

### 3.1 Система наследования переменных
```go
// services/inheritance.go
type InheritanceEngine struct {
    inventory *Inventory
    groupVars map[string]*VariableFile
    hostVars  map[string]*VariableFile
}

func (e *InheritanceEngine) ResolveHostVariables(hostName string) map[string]interface{}
func (e *InheritanceEngine) ResolveGroupVariables(groupName string) map[string]interface{}
func (e *InheritanceEngine) GetInheritancePath(elementType string, name string) []string
```

### 3.2 Управление внешними переменными
- Сканирование директорий group_vars и host_vars
- Загрузка и парсинг внешних файлов
- Установление связей между inventory и переменными
- CRUD операции для внешних файлов

### 3.3 Базовый парсер Jinja2 шаблонов
```go
// utils/jinja.go
type JinjaParser struct{}

func (p *JinjaParser) ParseTemplate(template string) (string, error)
func (p *JinjaParser) ExtractVariables(template string) []string
func (p *JinjaParser) ValidateSyntax(template string) error
```

### 3.4 Расширенные API эндпоинты
```go
// api/handlers.go
func GetInventory(w http.ResponseWriter, r *http.Request)
func GetInventoryTree(w http.ResponseWriter, r *http.Request)
func SaveInventory(w http.ResponseWriter, r *http.Request)
func ImportInventory(w http.ResponseWriter, r *http.Request)
func ExportInventory(w http.ResponseWriter, r *http.Request)

func GetGroupVariables(w http.ResponseWriter, r *http.Request)
func SaveGroupVariables(w http.ResponseWriter, r *http.Request)
func GetHostVariables(w http.ResponseWriter, r *http.Request)
func SaveHostVariables(w http.ResponseWriter, r *http.Request)

func CreateGroup(w http.ResponseWriter, r *http.Request)
func UpdateGroup(w http.ResponseWriter, r *http.Request)
func DeleteGroup(w http.ResponseWriter, r *http.Request)
func CreateHost(w http.ResponseWriter, r *http.Request)
func UpdateHost(w http.ResponseWriter, r *http.Request)
func DeleteHost(w http.ResponseWriter, r *http.Request)

func EncryptSecret(w http.ResponseWriter, r *http.Request)
func DecryptSecret(w http.ResponseWriter, r *http.Request)

func ValidateInventory(w http.ResponseWriter, r *http.Request)
func ResolveVariables(w http.ResponseWriter, r *http.Request)
```

## Этап 4: Frontend разработка - базовый интерфейс

### 4.1 Расширенная HTML структура
```html
<!-- frontend/index.html -->
<!DOCTYPE html>
<html>
<head>
    <title>Visual Inventory Editor</title>
    <link rel="stylesheet" href="css/style.css">
    <link rel="stylesheet" href="css/tree.css">
    <link rel="stylesheet" href="css/forms.css">
</head>
<body>
    <header>
        <h1>Ansible Inventory Editor</h1>
        <div class="toolbar">
            <button id="import-btn">Import</button>
            <button id="export-btn">Export</button>
            <button id="save-btn">Save</button>
            <button id="validate-btn">Validate</button>
        </div>
    </header>
    
    <main>
        <div class="sidebar">
            <div class="section-header">
                <h3>Inventory Structure</h3>
                <div class="tree-actions">
                    <button id="add-group-btn">+ Group</button>
                    <button id="add-host-btn">+ Host</button>
                </div>
            </div>
            <div id="inventory-tree"></div>
        </div>
        
        <div class="content">
            <div class="tabs">
                <button class="tab active" data-tab="properties">Properties</button>
                <button class="tab" data-tab="variables">Variables</button>
                <button class="tab" data-tab="inheritance">Inheritance</button>
            </div>
            
            <div id="properties-panel" class="panel active">
                <div id="property-editor"></div>
            </div>
            
            <div id="variables-panel" class="panel">
                <div class="panel-header">
                    <h3>Variables</h3>
                    <div class="variable-actions">
                        <button id="add-variable-btn">+ Variable</button>
                        <button id="load-external-btn">Load External</button>
                    </div>
                </div>
                <div id="variable-editor"></div>
            </div>
            
            <div id="inheritance-panel" class="panel">
                <div id="inheritance-viewer"></div>
            </div>
        </div>
    </main>
    
    <div id="modal" class="modal">
        <div class="modal-content"></div>
    </div>
    
    <script src="js/api.js"></script>
    <script src="js/inventory.js"></script>
    <script src="js/variables.js"></script>
    <script src="js/tree.js"></script>
    <script src="js/vault.js"></script>
    <script src="js/app.js"></script>
</body>
</html>
```

### 4.2 Расширенные CSS стили
- Адаптивный дизайн с использованием Flexbox/Grid
- Стили для многоуровневого дерева
- Стили для табов и панелей
- Стили для форм редактирования
- Модальные окна для работы с секретами

## Этап 5: Frontend разработка - расширенный функционал

### 5.1 Компонент дерева inventory
```javascript
// js/tree.js
class InventoryTree {
    constructor(container) {
        this.container = container;
        this.selectedNode = null;
        this.expandedNodes = new Set();
    }
    
    render(inventory) {
        // Рекурсивный рендеринг дерева
    }
    
    expandNode(path) {
        // Развернуть узел
    }
    
    collapseNode(path) {
        // Свернуть узел
    }
    
    selectNode(path) {
        // Выбрать узел
    }
    
    addGroup(parentPath, name) {
        // Добавить группу
    }
    
    addHost(groupPath, name) {
        // Добавить хост
    }
    
    removeNode(path) {
        // Удалить узел
    }
    
    moveNode(fromPath, toPath) {
        // Переместить узел
    }
}
```

### 5.2 Редактор переменных
```javascript
// js/variables.js
class VariableEditor {
    constructor(container) {
        this.container = container;
        this.currentTarget = null;
        this.currentType = null;
    }
    
    loadVariables(target, type) {
        // Загрузить переменные для цели
    }
    
    saveVariables() {
        // Сохранить переменные
    }
    
    addVariable(name, value, isSecret) {
        // Добавить переменную
    }
    
    removeVariable(name) {
        // Удалить переменную
    }
    
    markAsSecret(name) {
        // Пометить как секретную
    }
    
    resolveInheritance(path) {
        // Разрешить наследование
    }
    
    showExternalFiles() {
        // Показать внешние файлы
    }
}
```

### 5.3 Менеджер секретов
```javascript
// js/vault.js
class VaultManager {
    constructor() {
        this.password = null;
        this.encryptedVars = new Map();
    }
    
    async encryptValue(value, password) {
        // Шифровать значение
    }
    
    async decryptValue(encrypted, password) {
        // Дешифровать значение
    }
    
    showPasswordDialog() {
        // Показать диалог ввода пароля
    }
    
    cachePassword(password) {
        // Сохранить пароль в кэше
    }
    
    clearPassword() {
        // Очистить пароль
    }
}
```

### 5.4 Основная логика приложения
```javascript
// js/app.js
class App {
    constructor() {
        this.api = new ApiClient();
        this.inventoryTree = new InventoryTree(document.getElementById('inventory-tree'));
        this.variableEditor = new VariableEditor(document.getElementById('variable-editor'));
        this.vaultManager = new VaultManager();
        this.currentInventory = null;
    }
    
    async init() {
        // Инициализация приложения
    }
    
    setupEventListeners() {
        // Настройка обработчиков событий
    }
    
    async loadInventory() {
        // Загрузить inventory
    }
    
    async saveInventory() {
        // Сохранить inventory
    }
    
    handleImport() {
        // Обработать импорт
    }
    
    handleExport() {
        // Обработать экспорт
    }
    
    handleValidation() {
        // Обработать валидацию
    }
}
```

## Этап 6: Интеграция и тестирование

### 6.1 Интеграция frontend с backend
- Настройка CORS для локальной разработки
- Обработка ошибок API
- Индикаторы загрузки
- Оптимизация производительности

### 6.2 Тестирование
- Тестирование парсинга сложных структур YAML
- Тестирование наследования переменных
- Тестирование шифрования/дешифрования секретов
- Тестирование UI на различных устройствах
- Нагрузочное тестирование для больших inventory

## Этап 7: Документация и развертывание

### 7.1 Документация
- Инструкция по установке и запуску
- Описание API
- Руководство пользователя
- Примеры использования

### 7.2 Развертывание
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
    github.com/aymerick/raymond v2.0.0+incompatible // для Jinja2 шаблонов
)
```

## Примеры поддерживаемых структур

### Вложенные группы
```yaml
all:
  children:
    pub_kube:
      children:
        pub_vz_kube:
          children:
            pub_vz_kube_etcd:
              hosts:
                etcd1.example.com:
                etcd2.example.com:
            pub_vz_kube_master:
              hosts:
                master1.example.com:
                master2.example.com:
            pub_vz_kube_node:
              hosts:
                node1.example.com:
                node2.example.com:
```

### Внешние переменные
```yaml
# group_vars/pub_vz_kube/vars.yml
kube_cluster_subnet: 10.0.0.0/25
kube_pod_subnet: 10.0.4.0/22
kube_api_endpoint: kube-0
kube_cluster_name: kube-1
```

### Jinja2 шаблоны
```yaml
vars:
  etcd_listen_address: "{{ ansible_facts['default_ipv4']['address'] }}"
  kube_config_path: "/etc/kubernetes/{{ kube_cluster_name }}"
```

## Критерии успеха

1. ✅ Поддержка многоуровневых вложенных групп
2. ✅ Работа с внешними файлами переменных
3. ✅ Корректное наследование переменных
4. ✅ Базовая поддержка Jinja2 шаблонов
5. ✅ Интуитивный интерфейс для сложных структур
6. ✅ Безопасная работа с секретами
7. ✅ Валидация и анализ inventory
8. ✅ Импорт/экспорт сложных структур
9. ✅ Стабильная работа без ошибок