#!/bin/bash

# Цвета для вывода
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Конфигурация
API_HOST="http://localhost:8080"
DB_HOST="localhost"
DB_PORT="5432"
DB_NAME="project-sem-1"
DB_USER="validator"
DB_PASSWORD="val1dat0r"


if ! command -v psql 2>/dev/null; then
    echo "${RED}✗ Клиент PostgreSQL не установлен.${NC}"
    exit 1
fi

echo -n "Создаём таблицу в PostgreSQL..."
if PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -d $DB_NAME -a -f create_table_prices.sql 2>/dev/null; then
                echo -e "${GREEN}✓ таблица в PostgreSQL создана${NC}"
                exit 0
else
                echo -e "${RED}✗ Ошибка выполнения запроса${NC}"
                exit 2
fi
