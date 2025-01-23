#!/bin/sh

/usr/bin/localedef -i ru_RU -c -f UTF-8 -A /usr/share/locale/locale.alias ru_RU.UTF-8
LANG=ru_RU.utf8
export LANG

/usr/bin/apt -y install zip unzip
