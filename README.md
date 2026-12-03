# Финальный проект 1 семестра

REST API сервис для загрузки и выгрузки данных о ценах.

## Требования к системе

Аппаратные требования: минимум 2 ГБ ОЗУ и 2 ГБ свободного места на диске
Операционная система: Linux Ubuntu (рекомендуется актуальная LTS-версия)
СУБД: PostgreSQL >= 12 , стандартный порт 5432
Go lang >= 1.21

## Архитектура и кэширование

Реализовано **Lock-Free Lazy Caching**:
* **Таблица состояния (`price_cachefile`)**: хранит признак изменений (`changed`) и имя файла кэша (`cache_filename`).
* **Инвалидация**: триггеры на таблице `prices` сбрасывают кэш при любых изменениях данных.
* **Генерация и защита от гонок**: архив формируется по первому `GET`-запросу через `CopyTo` во временную директорию с проверкой через БД. Отфильтрованные запросы выполняются напрямую.

## Установка и запуск
Как установить и запустить приложение локально?

1. Установить и запустить СУБД PostgreSQL:
```
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql.service
```
2. Создать БД и пользователя:
```
su -l postgres
psql -v ON_ERROR_STOP=1 <<-EOF
CREATE DATABASE "project-sem-1";
CREATE USER validator WITH PASSWORD 'val1dat0r';"
GRANT ALL PRIVILEGES ON DATABASE "project-sem-1" TO validator;'
GRANT CREATE ON SCHEMA public TO validator;"
EOF
```
4. Установить Go lang:
`sudo apt install golang`

5. Склонируйте репозиторий проекта:
[git clone git@github.com:/itmo-devops-sem1-project-template.git](https://github.com/sshutdownow/itmo-devops-sem1-project.git)

6. Далее все действия выполняются в директории проекта:
`cd itmo-devops-sem1-project`

8. Создание необходимых таблиц в БД и компиляция приложения:
`sh scripts/prepare.sh`

9. Запуск приложения
`sh scripts/run.sh`
запустится Go-сервер `sem1d` на 8080 tcp-порту.

## Эндпоинты

* `POST /api/v0/prices` — загрузка прайс-листа в БД.
* `GET /api/v0/prices` — выгрузка архива с данными.


## Тестирование

Какие тесты проходит приложение?

Тесты всех уровней сложности:
 * корректность добавления данных через POST /api/v0/prices
 * корректность выгрузки данных через GET /api/v0/prices

Команда для запуска тестов:
`sh scripts/all_tests.sh [1|2|3]`

## Контакт
В случае вопросов можно обращаться Telegram: @IgorPopov_39
