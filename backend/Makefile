SHELL := /bin/sh

.PHONY: help run build test vet fmt migrate tidy docker-up docker-down

help: ## Показать доступные команды
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

run: ## Запустить API
	go run ./cmd/api

build: ## Собрать все пакеты
	go build ./...

test: ## Запустить тесты
	go test ./...

vet: ## Статический анализ
	go vet ./...

fmt: ## Форматирование
	gofmt -l -w .

migrate: ## Применить схему БД (AutoMigrate)
	go run ./cmd/migrate

tidy: ## Обновить зависимости
	go mod tidy

docker-up: ## Поднять PostgreSQL и API в Docker
	cd .. && docker compose up -d --build

docker-down: ## Остановить контейнеры
	cd .. && docker compose down
