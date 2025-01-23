#!/bin/bash

set -e

sudo /usr/bin/localedef -i ru_RU -c -f UTF-8 -A /usr/share/locale/locale.alias ru_RU.UTF-8
LANG=ru_RU.utf8
export LANG

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
        CREATE EXTENSION file_fdw;
        CREATE SERVER csvfdw FOREIGN DATA WRAPPER file_fdw;

        CREATE FOREIGN TABLE IF NOT EXISTS csvexp (
            id bigint NOT NULL,
            "name" varchar(255) NOT NULL,
            category varchar(255) NOT NULL,
            price numeric(8, 2) NOT NULL,
            create_date date NOT NULL
        )
        SERVER csvfdw
        OPTIONS (filename '/var/tmp/dataexp.csv', format 'csv', header 'true', delimiter ',');

        CREATE FOREIGN TABLE IF NOT EXISTS csvimp (
            id bigint NOT NULL,
            "name" varchar(255) NOT NULL,
            category varchar(255) NOT NULL,
            price numeric(8, 2) NOT NULL,
            create_date date NOT NULL
        )
        SERVER csvfdw
        OPTIONS (filename '/var/tmp/dataimp.csv', format 'csv', header 'true', delimiter ',');
EOSQL