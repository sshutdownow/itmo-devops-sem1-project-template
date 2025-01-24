# Финальный проект 1 семестра

REST API сервис для загрузки и выгрузки данных о ценах.

## Требования к системе

Операционная система: Linux (рекомендуется актуальная Ubuntu LTS)
Аппаратные требования: минимум 2 ГБ ОЗУ и 2 ГБ свободного места на диске
СУБД: PostgreSQL, стандартный порт 5432

## Установка и запуск
Как установить и запустить приложение локально?

1. Установить СУБД PostgreSQL:
```
apt update
apt install postgresql
```
2. Создать БД и пользователя:
```
su -l postgres
psql <<EOF
CREATE DATABASE "project-sem-1";
CREATE USER validator WITH PASSWORD 'val1dat0r';"
GRANT ALL PRIVILEGES ON DATABASE "project-sem-1" TO validator;'
GRANT CREATE ON SCHEMA public TO validator;"
EOF
```
4. Установить Go lang:
`apt install golang`

5. Склонируйте репозиторий проекта:
[git clone git@github.com:/itmo-devops-sem1-project-template.git](https://github.com/sshutdownow/itmo-devops-sem1-project.git)

Далее все действия выполняются в директории проекта: itmo-devops-sem1-project

6. Создание необходимых таблиц в БД и компиляция приложения:
`sh scripts/prepare.sh`


7. Запуск приложения
`sh scripts/run.sh`

запустится Go-сервер на 8080 tcp-порту.


## Тестирование

Какие тесты проходит приложение?
тесты простого уровня: корректность добавления данных через POST /api/v0/prices, корректность выгрузки данных через GET /api/v0/prices

Команда для тестов:
`sh scripts/all_tests.sh 1`

## Контакт
В случае вопросов можно обращаться Telegram: @IgorPopov_39
