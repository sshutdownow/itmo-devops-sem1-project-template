#!/bin/bash

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

if [ ! -x sem1d ] ; then
    echo -e "${RED}Файл приложения 'sem1d' отсутствует.${NC}"
    exit 1
fi

echo -n "Запуск приложения..."
nohup ./sem1d --dburl="${DATABASE_URL}" >& /dev/null &
if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✓ Готово.${NC} PID $!"
    else
        echo -e "${RED}✗ Ошибка.${NC}"
        exit 2
fi
