# Подключаем файл .env
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Подключение к бд
DB_DSN := "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)"

# общая команда для работы с миграциями 
MIGRATE := migrate -path ./migrations -database $(DB_DSN)

# создание новой миграции (создает 2 новых файла миграции - up и down)
migrate-new:
	migrate create -ext sql -dir ./migrations ${NAME}

# применение миграция

migrate:
	$(MIGRATE) up

# откат миграций
migrate-down:
	$(MIGRATE) down

# запуск прилы
run:
	go run cmd/app/main.go 

gen-tasks:
	oapi-codegen -config openapi/.openapi -include-tags tasks -package tasks openapi/openapi.yaml > ./internal/web/tasks/api.gen.go

gen-users:
	oapi-codegen -config openapi/.openapi -include-tags users -package users openapi/openapi.yaml > ./internal/web/users/api.gen.go
	
gen: gen-tasks gen-users

lint:
	golangci-lint run -v --color=auto 

test:
	go test ./... -v
