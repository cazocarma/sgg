SHELL := /bin/bash
ENV_FILE := .env
COMPOSE := docker compose --env-file $(ENV_FILE) -f docker-compose.yml

ifeq ($(SGG_ENV),prd)
  COMPOSE += -f docker-compose.prd.yml
else
  COMPOSE += -f docker-compose.dev.yml
endif

.PHONY: help setup-env doctor up down down-v ps logs logs-backend logs-frontend db-migrate config

help:
	@grep -E '^[a-zA-Z_-]+:.*?##' $(MAKEFILE_LIST) | sort | awk 'BEGIN{FS=":.*?## "}{printf "  %-16s %s\n", $$1, $$2}'

setup-env: ## Copia .env.example a .env
	@test -f $(ENV_FILE) || (cp .env.example $(ENV_FILE) && chmod 600 $(ENV_FILE) && echo "creado .env")

doctor: ## Valida .env y overlay
	@test -f $(ENV_FILE) || { echo "falta .env (corre make setup-env)"; exit 1; }
	@grep -q '^SGG_API_TOKEN=' $(ENV_FILE) || { echo "falta SGG_API_TOKEN"; exit 1; }
	@echo "OK: .env presente y con token"

up: doctor ## Levanta el stack
	$(COMPOSE) up -d --build

down: ## Baja el stack (preserva volúmenes)
	$(COMPOSE) down

down-v: ## Baja el stack y BORRA volúmenes
	$(COMPOSE) down -v

ps: ## Estado de servicios
	$(COMPOSE) ps

logs: ## Logs de todo
	$(COMPOSE) logs -f

logs-backend: ## Logs del backend
	$(COMPOSE) logs -f backend

logs-frontend: ## Logs del frontend
	$(COMPOSE) logs -f frontend

db-migrate: ## Corre migraciones a mano
	$(COMPOSE) run --rm migrate

config: ## Muestra el compose interpolado
	$(COMPOSE) config
