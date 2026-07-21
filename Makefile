.PHONY: help dev up down test clean logs build

help:
	@echo "🍎 Fruit Store API — Makefile"
	@echo ""
	@echo "make dev          Inicia tudo com Docker Compose (recomendado)"
	@echo "make up           docker compose up --build"
	@echo "make down         docker compose down"
	@echo "make logs         Mostra logs de todos os containers"
	@echo "make test         Roda testes"
	@echo "make build        Build dos binários"
	@echo "make clean        Remove containers e volumes"
	@echo ""

dev:
	docker compose up --build

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

test:
	go test ./... -v

build:
	go build ./cmd/api
	go build ./cmd/consumer
	go build ./cmd/seed

clean:
	docker compose down -v
