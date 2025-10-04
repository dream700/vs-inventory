# Спецификация API Visual Inventory Editor

## Обзор

API предоставляет RESTful интерфейс для работы с Ansible inventory в YAML формате, включая поддержку шифрования через Ansible Vault.

## Базовый URL

```
http://localhost:8080/api
```

## Эндпоинты

### 1. Получение inventory

**GET** `/inventory`

Получает текущий inventory в формате JSON.

**Ответ:**
```json
{
  "success": true,
  "data": {
    "all": {
      "children": {
        "webservers": {
          "hosts": {
            "web1.example.com": {
              "ansible_host": "192.168.1.10",
              "ansible_user": "admin",
              "http_port": 80
            }
          },
          "vars": {
            "http_port": 80,
            "max_clients": 200
          }
        }
      },
      "vars": {
        "ntp_server": "pool.ntp.org",
        "environment": "production"
      }
    }
  }
}
```

### 2. Сохранение inventory

**POST** `/inventory`

Сохраняет inventory, отправленный в формате JSON.

**Тело запроса:**
```json
{
  "all": {
    "children": {
      "webservers": {
        "hosts": {
          "web1.example.com": {
            "ansible_host": "192.168.1.10",
            "ansible_user": "admin",
            "http_port": 80
          }
        },
        "vars": {
          "http_port": 80,
          "max_clients": 200
        }
      }
    },
    "vars": {
      "ntp_server": "pool.ntp.org",
      "environment": "production"
    }
  }
}
```

**Ответ:**
```json
{
  "success": true,
  "message": "Inventory saved successfully"
}
```

### 3. Импорт inventory

**POST** `/inventory/import`

Импортирует inventory из YAML файла.

**Тело запроса:** `multipart/form-data`
- `file`: YAML файл inventory

**Ответ:**
```json
{
  "success": true,
  "message": "Inventory imported successfully",
  "data": {
    "all": {
      // Структура inventory в формате JSON
    }
  }
}
```

### 4. Экспорт inventory

**GET** `/inventory/export`

Экспортирует текущий inventory в формате YAML.

**Ответ:** YAML файл с заголовком `Content-Disposition: attachment; filename="inventory.yml"`

### 5. Шифрование секрета

**POST** `/vault/encrypt`

Шифрует значение с использованием Ansible Vault.

**Тело запроса:**
```json
{
  "value": "secret_password",
  "vaultPassword": "my_vault_password"
}
```

**Ответ:**
```json
{
  "success": true,
  "data": {
    "encrypted": "!vault |\n  $ANSIBLE_VAULT;1.1;AES256\n  6638643965316233646462623534..."
  }
}
```

### 6. Дешифрование секрета

**POST** `/vault/decrypt`

Дешифрует значение из Ansible Vault.

**Тело запроса:**
```json
{
  "encrypted": "!vault |\n  $ANSIBLE_VAULT;1.1;AES256\n  6638643965316233646462623534...",
  "vaultPassword": "my_vault_password"
}
```

**Ответ:**
```json
{
  "success": true,
  "data": {
    "decrypted": "secret_password"
  }
}
```

## Структуры данных

### Inventory

```go
type Inventory struct {
    All   Group            `yaml:"all" json:"all"`
    Groups map[string]Group `yaml:",inline" json:"groups,omitempty"`
}
```

### Group

```go
type Group struct {
    Hosts    map[string]Host      `yaml:"hosts,omitempty" json:"hosts,omitempty"`
    Children map[string]Group     `yaml:"children,omitempty" json:"children,omitempty"`
    Vars     map[string]interface{} `yaml:"vars,omitempty" json:"vars,omitempty"`
}
```

### Host

```go
type Host struct {
    AnsibleHost string             `yaml:"ansible_host,omitempty" json:"ansible_host,omitempty"`
    AnsibleUser string             `yaml:"ansible_user,omitempty" json:"ansible_user,omitempty"`
    AnsiblePort int                `yaml:"ansible_port,omitempty" json:"ansible_port,omitempty"`
    Vars        map[string]interface{} `yaml:",inline,omitempty" json:"vars,omitempty"`
}
```

## Обработка ошибок

Все эндпоинты возвращают ошибки в следующем формате:

```json
{
  "success": false,
  "error": {
    "code": "INVALID_YAML",
    "message": "Invalid YAML format",
    "details": "Parse error at line 10: mapping values are not allowed here"
  }
}
```

### Коды ошибок

- `INVALID_YAML` - Ошибка парсинга YAML
- `VAULT_ENCRYPTION_ERROR` - Ошибка шифрования Vault
- `VAULT_DECRYPTION_ERROR` - Ошибка дешифрования Vault
- `INVALID_INVENTORY_STRUCTURE` - Некорректная структура inventory
- `FILE_NOT_FOUND` - Файл не найден
- `INTERNAL_ERROR` - Внутренняя ошибка сервера

## Примеры использования

### JavaScript

```javascript
// Получение inventory
async function getInventory() {
    const response = await fetch('/api/inventory');
    const result = await response.json();
    if (result.success) {
        return result.data;
    } else {
        throw new Error(result.error.message);
    }
}

// Сохранение inventory
async function saveInventory(inventory) {
    const response = await fetch('/api/inventory', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(inventory)
    });
    const result = await response.json();
    if (!result.success) {
        throw new Error(result.error.message);
    }
    return result;
}

// Шифрование секрета
async function encryptSecret(value, vaultPassword) {
    const response = await fetch('/api/vault/encrypt', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ value, vaultPassword })
    });
    const result = await response.json();
    if (result.success) {
        return result.data.encrypted;
    } else {
        throw new Error(result.error.message);
    }
}
```

### cURL

```bash
# Получение inventory
curl -X GET http://localhost:8080/api/inventory

# Сохранение inventory
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{"all":{"vars":{"environment":"production"}}}'

# Импорт inventory
curl -X POST http://localhost:8080/api/inventory/import \
  -F "file=@inventory.yml"

# Шифрование секрета
curl -X POST http://localhost:8080/api/vault/encrypt \
  -H "Content-Type: application/json" \
  -d '{"value":"secret_password","vaultPassword":"my_vault_password"}'
```

## Ограничения

1. Максимальный размер файла для импорта: 10MB
2. Максимальное количество хостов: 1000
3. Максимальное количество групп: 100
4. Максимальный размер секрета для шифрования: 1KB

## Безопасность

1. Все запросы валидируются на стороне сервера
2. Пароль Vault не хранится на сервере между запросами
3. Поддержка CORS для локальной разработки
4. Защита от XSS атак при обработке пользовательских данных