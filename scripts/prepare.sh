#!/bin/bash

# Цвета для вывода
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# уже установлны
# sudo /usr/bin/apt-get update
# sudo /usr/bin/apt-get -y install zip unzip

# директория для экспорта zip-файлов
sudo mkdir -p -m 1777 /wwwroot

# Конфигурация
API_HOST="http://localhost:8080"
DB_HOST="localhost"
DB_PORT="5432"
DB_NAME="project-sem-1"
export PGUSER="validator"
export PGPASSWORD="val1dat0r"


if ! command -v psql 2>/dev/null; then
    echo "${RED}✗ Клиент PostgreSQL не установлен.${NC}"
    exit 1
fi

echo -n "Создаём таблицу в PostgreSQL..."
if psql -h $DB_HOST -U $PGUSER -d $DB_NAME -q -b -f create_table_prices.sql 2>/dev/null; then
                echo -e "${GREEN}✓ таблица в PostgreSQL создана${NC}"
else
                echo -e "${RED}✗ Ошибка выполнения запроса${NC}"
                exit 2
fi

echo -n "Компилируем приложение..."
if go build -o sem1d main.go ; then
                echo -e "${GREEN}✓ Готово${NC}"
else
                echo -e "${RED}✗ Ошибка${NC}"
                exit 3
fi


echo -n "Создаём процедуры в PostgreSQL..."
if sudo -u postgres psql -h $DB_HOST -U postgres -d $DB_NAME -q -b -f create_proc_prices.sql 2>/dev/null; then
                echo -e "${GREEN}✓ таблица в PostgreSQL создана${NC}"
else
                echo -e "${RED}✗ Ошибка выполнения запроса${NC}"
                exit 4
fi
