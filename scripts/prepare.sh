#!/bin/bash

# Цвета для вывода
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color


# уже установлны
# sudo /usr/bin/apt-get update
# sudo /usr/bin/apt-get -y install zip unzip

sudo /usr/bin/localedef -i ru_RU -c -f UTF-8 -A /usr/share/locale/locale.alias ru_RU.UTF-8
LANG=ru_RU.utf8
export LANG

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
if PGPASSWORD="$DB_PASSWORD" psql -h $DB_HOST -U $DB_USER -d $DB_NAME -q -a -f create_table_prices.sql 2>/dev/null; then
                echo -e "${GREEN}✓ таблица в PostgreSQL создана${NC}"
else
                echo -e "${RED}✗ Ошибка выполнения запроса${NC}"
                exit 2
fi

PGPASSWORD="$DB_PASSWORD" \
psql -h $DB_HOST -U $DB_USER -d $DB_NAME -q -a -c "\copy prices from program '/usr/bin/unzip -p sample_data.zip'"

echo -n "Компилируем приложение..."
if go build -o sem1d main.go ; then
                echo -e "${GREEN}✓ Готово${NC}"
else
                echo -e "${RED}✗ Ошибка${NC}"
                exit 3
fi
