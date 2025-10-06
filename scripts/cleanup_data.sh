#!/bin/bash

# Скрипт для очистки папки data после тестов
# Использование: ./scripts/cleanup_data.sh

# Определяем пути
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DATA_DIR="$PROJECT_ROOT/prototype/data"

echo "Очистка папки data: $DATA_DIR"

# Проверяем существование папки
if [ -d "$DATA_DIR" ]; then
    # Удаляем содержимое папки, но оставляем саму папку
    echo "Удаление содержимого папки data..."
    rm -rf "$DATA_DIR"/*
    
    # Также удаляем скрытые файлы
    rm -rf "$DATA_DIR"/.[^.]*
    
    # Проверяем, что папка теперь пуста
    if [ -z "$(ls -A "$DATA_DIR" 2>/dev/null)" ]; then
        echo "Папка data успешно очищена"
    else
        echo "Предупреждение: папка data не полностью очищена"
        ls -la "$DATA_DIR"
    fi
else
    echo "Папка data не существует, очистка не требуется"
fi

echo "Очистка завершена"