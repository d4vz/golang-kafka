.PHONY: help run-orchestrator run-consumer build-orchestrator build-consumer test clean install-deps

# Variáveis
ORCHESTRATOR_CMD = ./cmd/billing-orchestrator
ORCHESTRATOR_BINARY = bin/billing-orchestrator
CONSUMER_CMD = ./cmd/billing-consumer
CONSUMER_BINARY = bin/billing-consumer

# Cores para output
GREEN  := \033[0;32m
YELLOW := \033[0;33m
NC     := \033[0m

## help: Mostra este menu de ajuda
help:
	@echo 'Uso:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## run-orchestrator: Executa o billing orchestrator
run-orchestrator:
	@echo "$(GREEN)Iniciando billing-orchestrator...$(NC)"
	@go run $(ORCHESTRATOR_CMD)/main.go

## run-consumer: Executa o billing consumer
run-consumer:
	@echo "$(GREEN)Iniciando billing-consumer...$(NC)"
	@go run $(CONSUMER_CMD)/main.go

## build-orchestrator: Compila o billing orchestrator
build-orchestrator:
	@echo "$(GREEN)Compilando billing-orchestrator...$(NC)"
	@mkdir -p bin
	@go build -o $(ORCHESTRATOR_BINARY) $(ORCHESTRATOR_CMD)/main.go
	@echo "$(GREEN)Binário criado em $(ORCHESTRATOR_BINARY)$(NC)"

## build-consumer: Compila o billing consumer
build-consumer:
	@echo "$(GREEN)Compilando billing-consumer...$(NC)"
	@mkdir -p bin
	@go build -o $(CONSUMER_BINARY) $(CONSUMER_CMD)/main.go
	@echo "$(GREEN)Binário criado em $(CONSUMER_BINARY)$(NC)"

## test: Executa todos os testes
test:
	@echo "$(GREEN)Executando testes...$(NC)"
	@go test -v ./...

## test-coverage: Executa testes com cobertura
test-coverage:
	@echo "$(GREEN)Executando testes com cobertura...$(NC)"
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Relatório de cobertura gerado em coverage.html$(NC)"

## install-deps: Instala as dependências do projeto
install-deps:
	@echo "$(GREEN)Instalando dependências...$(NC)"
	@go mod download
	@go mod tidy

## clean: Remove binários e arquivos temporários
clean:
	@echo "$(YELLOW)Limpando arquivos temporários...$(NC)"
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "$(GREEN)Limpeza concluída!$(NC)"

## build-all: Compila todos os projetos na pasta cmd
build-all:
	@echo "$(GREEN)Compilando todos os projetos...$(NC)"
	@mkdir -p bin
	@for dir in cmd/*; do \
		if [ -d "$$dir" ]; then \
			project=$$(basename $$dir); \
			echo "$(YELLOW)Compilando $$project...$(NC)"; \
			go build -o bin/$$project $$dir/main.go; \
		fi \
	done
	@echo "$(GREEN)Compilação concluída!$(NC)"

## kafka-up: Inicia o Kafka e Zookeeper com Docker
kafka-up:
	@echo "$(GREEN)Iniciando Kafka e Zookeeper...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)Kafka rodando em localhost:9092$(NC)"
	@echo "$(GREEN)Kafka UI disponível em http://localhost:8090$(NC)"

## kafka-down: Para o Kafka e Zookeeper
kafka-down:
	@echo "$(YELLOW)Parando Kafka e Zookeeper...$(NC)"
	@docker-compose down

## kafka-logs: Mostra os logs do Kafka
kafka-logs:
	@docker-compose logs -f kafka

