#!/bin/bash

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

sudo mkdir -p -m 1777 /wwwroot

#echo -n "Building app..."
#go build -o sem1d main.go
#if [[ $? -eq 0 ]]; then
#    echo -e "${GREEN}OK${NC}"
#else
#    echo -e "${RED}Failed.${NC}"
#    exit 1
#fi

if [ -x sem1d ] ; then
    nohup ./sem1d >& /dev/null &
    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}Daemon started. PID $! ${NC}"
    else
        echo -e "${RED}Daemon start failed.${NC}"
        exit 3
    fi
else
    echo -e "${RED}No executable found.${NC}"
    exit 2
fi
