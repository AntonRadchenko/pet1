![CI](https://github.com/AntonRadchenko/pet1/actions/workflows/ci.yml/badge.svg)

## Запуск базы данных (PostgreSQL)

База данных запускается в Docker-контейнере:

```bash
docker run --name pet1-postgres \
    -e POSTGRES_USER=postgres \
    -e POSTGRES_PASSWORD=<DB_PASSWORD> \
    -e POSTGRES_DB=postgres \
    -p 5432:5432 \
    -d postgres:16
```

Параметры подключения:
- Host: localhost
- Port: 5432
- User: postgres
- Password: <DB_PASSWORD>
- DB: postgres
- SSL Mode: disable

## Накатывание миграций

Миграции схемы БД находятся в папке migrations/

Применить все миграции: 
```bash
make migrate
```

Откатить все миграции:
```bash
make migrate-down
```

Создать новую миграцию:
```bash
make migrate-new NAME=название_миграции
```

## Генерация кода из спецификации OpenAPI

Сгенерировать все разом:
```bash
make gen
```

Сгенерировать по отдельности:
```bash
make gen-tasks
make gen-users
```

## Переменные окружения 

Проект использует переменные окружения через `.env` файл. Создайте `.env` в корне проекта на основе примера:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=<ваш_пароль>
DB_NAME=postgres
DB_SSLMODE=disable
```

*Примечание: переменная `DB_PASSWORD` является обязательной для запуска приложения.*

## Запуск приложения

Запуск HTTP-сервера:
```bash
make run
```

## Примеры curl-запросов на каждую ручку

**Пользователи (/users):**

1) Получить список всех пользователей:
```bash
curl -X GET http://localhost:8080/users
```

2) Создать пользователя:
```bash
curl -X POST http://localhost:8080/users \
    -H "Content-Type: application/json" \
    -d '{"email": "user@example.com", "password": "123"}'
```

3) Удалить пользователя:
```bash
curl -X DELETE http://localhost:8080/users/1
```

**Задачи (/tasks):**

1) Получить список всех задач:
```bash
curl -X GET http://localhost:8080/tasks
```

2) Создать новую задачу:
```bash
curl -X POST http://localhost:8080/tasks \
    -H "Content-Type: application/json" \
    -d '{"task": "task1", "is_done": false, "user_id": 1}'
```

3) Обновить задачу:
```bash
curl -X PATCH http://localhost:8080/tasks/1 \
    -H "Content-Type: application/json" \
    -d '{"is_done": true}'
```

4) Удалить задачу:
```bash
curl -X DELETE http://localhost:8080/tasks/1
```
