# Расширенная спецификация API Visual Inventory Editor

## Обзор

API предоставляет RESTful интерфейс для работы с Ansible inventory в YAML формате, включая поддержку вложенных групп, внешних переменных и шифрования через Ansible Vault.

## Базовый URL

```
REDACTEDn33
```

## Эндпоинты

### Управление inventory

#### 1. Получение полного inventory

**GET** `/inventory`

Получает полный inventory включая все переменные и структуру.

**Ответ:**
```json
{
  "success": true,
  "data": {
    "all": {
      "children": {
        "pub_kube": {
          "name": "pub_kube",
          "path": ["pub_kube"],
          "vars": {
            "etcd_listen_address": "{{ ansible_facts['default_ipv4']['address'] }}"
          },
          "children": {
            "pub_vz_kube": {
              "name": "pub_vz_kube",
              "path": ["pub_kube", "pub_vz_kube"],
              "children": {
                "pub_vz_kube_etcd": {
                  "name": "pub_vz_kube_etcd",
                  "path": ["pub_kube", "pub_vz_kube", "pub_vz_kube_etcd"],
                  "hosts": {
                    "etcd1.example.com": {
                      "name": "etcd1.example.com",
                      "group": "pub_vz_kube_etcd",
                      "ansible_host": "REDACTEDn34"
                    }
                  }
                }
              }
            }
          }
        }
      },
      "vars": {
        "environment": "production"
      }
    }
  }
}
```

#### 2. Получение структуры дерева

**GET** `/inventory/tree`

Получает только структуру дерева без переменных.

**Ответ:**
```json
{
  "success": true,
  "data": {
    "name": "all",
    "type": "group",
    "path": [],
    "children": [
      {
        "name": "pub_kube",
        "type": "group",
        "path": ["pub_kube"],
        "children": [
          {
            "name": "pub_vz_kube",
            "type": "group",
            "path": ["pub_kube", "pub_vz_kube"],
            "children": [
              {
                "name": "pub_vz_kube_etcd",
                "type": "group",
                "path": ["pub_kube", "pub_vz_kube", "pub_vz_kube_etcd"],
                "hosts": [
                  {
                    "name": "etcd1.example.com",
                    "type": "host",
                    "path": ["pub_kube", "pub_vz_kube", "pub_vz_kube_etcd", "etcd1.example.com"]
                  }
                ]
              }
            ]
          }
        ]
      }
    ]
  }
}
```

#### 3. Сохранение inventory

**POST** `/inventory`

Сохраняет inventory, отправленный в формате JSON.

**Тело запроса:**
```json
{
  "all": {
    "children": {
      "pub_kube": {
        "vars": {
          "etcd_listen_address": "{{ ansible_facts['default_ipv4']['address'] }}"
        },
        "children": {
          "pub_vz_kube": {
            "children": {
              "pub_vz_kube_etcd": {
                "hosts": {
                  "etcd1.example.com": {
                    "ansible_host": "REDACTEDn34"
                  }
                }
              }
            }
          }
        }
      }
    },
    "vars": {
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

#### 4. Импорт inventory

**POST** `/inventory/import`

Импортирует inventory из YAML файла с автоматическим обнаружением внешних переменных.

**Тело запроса:** `multipart/form-data`
- `file`: YAML файл inventory

**Ответ:**
```json
{
  "success": true,
  "message": "Inventory imported successfully",
  "data": {
    "inventory": {
      // Структура inventory в формате JSON
    },
    "externalFiles": [
      {
        "path": "group_vars/pub_vz_kube/vars.yml",
        "type": "group_vars",
        "name": "pub_vz_kube"
      }
    ]
  }
}
```

#### 5. Экспорт inventory

**GET** `/inventory/export`

Экспортирует текущий inventory в формате YAML с учетом внешних файлов.

**Параметры запроса:**
- `includeExternal` (boolean): Включать ли внешние файлы переменных

**Ответ:** ZIP архив с YAML файлами или отдельный YAML файл

### Управление группами

#### 6. Создание группы

**POST** `/groups`

Создает новую группу в указанной родительской группе.

**Тело запроса:**
```json
{
  "name": "new_group",
  "parentPath": ["pub_kube", "pub_vz_kube"],
  "vars": {
    "new_var": "value"
  }
}
```

**Ответ:**
```json
{
  "success": true,
  "data": {
    "name": "new_group",
    "path": ["pub_kube", "pub_vz_kube", "new_group"],
    "vars": {
      "new_var": "value"
    }
  }
}
```

#### 7. Обновление группы

**PUT** `/groups/{groupName}`

Обновляет параметры группы.

**Тело запроса:**
```json
{
  "vars": {
    "updated_var": "new_value"
  }
}
```

#### 8. Удаление группы

**DELETE** `/groups/{groupName}`

Удаляет группу и все ее дочерние элементы.

**Ответ:**
```json
{
  "success": true,
  "message": "Group deleted successfully"
}
```

### Управление хостами

#### 9. Создание хоста

**POST** `/hosts`

Создает новый хост в указанной группе.

**Тело запроса:**
```json
{
  "name": "new_host.example.com",
  "groupPath": ["pub_kube", "pub_vz_kube", "pub_vz_kube_etcd"],
  "ansible_host": "REDACTEDn35",
  "ansible_user": "admin",
  "vars": {
    "custom_var": "value"
  }
}
```

#### 10. Обновление хоста

**PUT** `/hosts/{hostName}`

Обновляет параметры хоста.

#### 11. Удаление хоста

**DELETE** `/hosts/{hostName}`

Удаляет хост из inventory.

### Управление переменными

#### 12. Получение переменных группы

**GET** `/variables/groups/{groupName}`

Получает переменные для указанной группы, включая унаследованные.

**Ответ:**
```json
{
  "success": true,
  "data": {
    "direct": {
      "etcd_listen_address": "{{ ansible_facts['default_ipv4']['address'] }}"
    },
    "inherited": {
      "environment": "production"
    },
    "resolved": {
      "etcd_listen_address": "{{ ansible_facts['default_ipv4']['address'] }}",
      "environment": "production"
    },
    "externalFile": {
      "path": "group_vars/pub_vz_kube/vars.yml",
      "exists": true
    }
  }
}
```

#### 13. Сохранение переменных группы

**POST** `/variables/groups/{groupName}`

Сохраняет переменные для группы.

**Тело запроса:**
```json
{
  "vars": {
    "new_var": "value",
    "secret_var": "!vault |\n  $ANSIBLE_VAULT;1.1;AES256\n  663..."
  },
  "saveToExternal": true
}
```

#### 14. Получение переменных хоста

**GET** `/variables/hosts/{hostName}`

Получает переменные для указанного хоста.

#### 15. Сохранение переменных хоста

**POST** `/variables/hosts/{hostName}`

Сохраняет переменные для хоста.

#### 16. Получение внешних файлов переменных

**GET** `/variables/external`

Получает список всех внешних файлов переменных.

**Ответ:**
```json
{
  "success": true,
  "data": [
    {
      "path": "group_vars/pub_vz_kube/vars.yml",
      "type": "group_vars",
      "name": "pub_vz_kube",
      "variables": {
        "kube_cluster_subnet": "10.0.0.0/25",
        "kube_pod_subnet": "10.0.4.0/22"
      },
      "isEncrypted": {
        "kube_cluster_subnet": false,
        "kube_pod_subnet": false
      }
    }
  ]
}
```

### Работа с секретами

#### 17. Шифрование секрета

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

#### 18. Дешифрование секрета

**POST** `/vault/decrypt`

Дешифрует значение из Ansible Vault.

#### 19. Проверка статуса Vault

**POST** `/vault/status`

Проверяет корректность пароля Vault.

### Анализ и валидация

#### 20. Валидация inventory

**POST** `/inventory/validate`

Проверяет корректность структуры inventory.

**Ответ:**
```json
{
  "success": true,
  "data": {
    "valid": true,
    "errors": [],
    "warnings": [
      {
        "type": "orphaned_host",
        "message": "Host etcd1.example.com is also defined in group pub_vz_kube_master"
      }
    ]
  }
}
```

#### 21. Разрешение переменных для хоста

**GET** `/inventory/resolve/{hostName}`

Получает все разрешенные переменные для хоста с учетом наследования.

**Ответ:**
```json
{
  "success": true,
  "data": {
    "host": "etcd1.example.com",
    "variables": {
      "ansible_host": "REDACTEDn34",
      "environment": "production",
      "kube_cluster_subnet": "10.0.0.0/25",
      "etcd_listen_address": "REDACTEDn36" // разрешенный шаблон
    },
    "inheritanceChain": [
      {
        "source": "all",
        "variables": ["environment"]
      },
      {
        "source": "pub_kube",
        "variables": ["etcd_listen_address"]
      },
      {
        "source": "group_vars/pub_vz_kube",
        "variables": ["kube_cluster_subnet"]
      }
    ]
  }
}
```

#### 22. Анализ наследования переменных

**GET** `/inventory/inheritance/{groupName}`

Анализирует наследование переменных для группы.

## Структуры данных

### Расширенная модель Inventory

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
- `GROUP_NOT_FOUND` - Группа не найдена
- `HOST_NOT_FOUND` - Хост не найден
- `VARIABLE_FILE_NOT_FOUND` - Файл переменных не найден
- `INHERITANCE_CYCLE` - Обнаружен цикл в наследовании
- `TEMPLATE_SYNTAX_ERROR` - Ошибка синтаксиса шаблона
- `FILE_NOT_FOUND` - Файл не найден
- `INTERNAL_ERROR` - Внутренняя ошибка сервера

## Примеры использования

### JavaScript

```javascript
// Получение структуры дерева
async function getInventoryTree() {
    const response = await fetch('/api/inventory/tree');
    const result = await response.json();
    if (result.success) {
        return result.data;
    } else {
        throw new Error(result.error.message);
    }
}

// Создание новой группы
async function createGroup(name, parentPath, vars) {
    const response = await fetch('/api/groups', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ name, parentPath, vars })
    });
    const result = await response.json();
    if (!result.success) {
        throw new Error(result.error.message);
    }
    return result.data;
}

// Разрешение переменных для хоста
async function resolveHostVariables(hostName) {
    const response = await fetch(`/api/inventory/resolve/${hostName}`);
    const result = await response.json();
    if (result.success) {
        return result.data;
    } else {
        throw new Error(result.error.message);
    }
}
```

### cURL

```bash
# Получение структуры дерева
curl -X GET REDACTEDn37

# Создание новой группы
curl -X POST REDACTEDn38 \
  -H "Content-Type: application/json" \
  -d '{"name":"new_group","parentPath":["pub_kube"],"vars":{"new_var":"value"}}'

# Разрешение переменных для хоста
curl -X GET REDACTEDn39
```

## Ограничения

1. Максимальный размер файла для импорта: 10MB
2. Максимальное количество хостов: 1000
3. Максимальное количество групп: 100
4. Максимальная глубина вложенности групп: 10 уровней
5. Максимальный размер секрета для шифрования: 1KB

## Безопасность

1. Все запросы валидируются на стороне сервера
2. Пароль Vault не хранится на сервере между запросами
3. Поддержка CORS для локальной разработки
4. Защита от XSS атак при обработке пользовательских данных
5. Валидация путей файловой системы для предотвращения directory traversal