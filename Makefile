ADDR    ?= 127.0.0.1:3030
DB      ?= daily.db
BIN_DIR ?= bin
SOUNDS  ?= $(BIN_DIR)/sons
BIN     := $(BIN_DIR)/daily-randomizer

.DEFAULT_GOAL := help

.PHONY: help run build start test test-go test-js vet fmt fmt-check check clean

help: ## Lista os comandos
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-10s %s\n", $$1, $$2}'

run: ## Roda o servidor (ADDR, DB e SOUNDS podem ser trocados)
	go run . -addr $(ADDR) -db $(DB) -sounds $(SOUNDS)

build: ## Gera o binário em bin/daily-randomizer
	go build -o $(BIN) .

start: build ## Compila e roda o binário
	$(BIN) -addr $(ADDR) -db $(DB) -sounds $(SOUNDS)

test: test-go test-js ## Roda todos os testes

test-go: ## Testes do servidor (Go, com -race)
	go test -race -count=1 ./...

test-js: ## Testes da lógica da tela (Node)
	TZ=America/Sao_Paulo node --test webtest/

vet: ## Análise estática do Go
	go vet ./...

fmt: ## Formata o código Go
	gofmt -w .

fmt-check: ## Falha se algum arquivo Go não estiver formatado
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "rode: make fmt"; exit 1; }

check: fmt-check vet test ## Formatação, análise e testes

clean: ## Apaga só o binário gerado (banco e sons não são tocados)
	rm -f $(BIN)
