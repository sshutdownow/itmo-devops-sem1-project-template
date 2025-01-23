#!/bin/bash

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

# для go app
PGHOST="localhost"
PGPORT="5432"
PGDATABASE="project-sem-1"
PGUSER="validator"
PGPASSWORD="val1dat0r"

if [ -x sem1d ] ; then
    nohup ./sem1d &
    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}Daemon started. PID $! ${NC}"
    else
        echo -e "${RED}Daemon start failed.${NC}"
        exit 2
    fi
else
    echo -e "${RED}No executable found.${NC}"
    exit 1
fi
