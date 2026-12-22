# Переменные для сборки
PROTO_ROOT=api/proto
PROTO_PATH=api/proto/example-service/v1
PROTO_OUT=pkg/api/grpc/example/v1
OPEN_API_OUT=pkg/api/http/example/v1
MODULE_NAME=github.com/ElfAstAhe/go-service-template
SERVER_BINARY_NAME=example-service
SERVER_BUILD_DIR=./cmd/example-service
VERSION=0.1.0
BUILD_TIME=$(shell date +'%Y/%m/%d_%H:%M:%S')
STAGE=DEV
RELEASE_LDFLAGS := -s -w \
	-X '$(MODULE_NAME)/internal/example/config.AppVersion=$(VERSION)' \
	-X '$(MODULE_NAME)/internal/example/config.AppName=forge-go example-service' \
	-X '$(MODULE_NAME)/internal/example/config.AppBuildTime=$(BUILD_TIME)'

.PHONY: help gen-proto gen-swagger gen-http-client gen-mocks gen-sources build build-release build-release-linux-amd64 build-release-linux-arm64 build-release-win-x64 build-only run run-help test test-race bench static-check lint lint-revive clean update-deps
# Показывает это руководство (выполняется по умолчанию)
help:
	@echo "Доступные команды для сборки и тестирования:"
	@echo "------------------------------------------------------------------------"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-26s\033[0m %s\n", $$1, $$2}'
	@echo "------------------------------------------------------------------------"

# Генерация gRPC кода
gen-proto: ## Сгенерировать gRPC код (Go & gRPC) из Protobuf файлов
	mkdir -p $(PROTO_OUT)
	protoc \
		-I $(PROTO_ROOT) \
		--go_out=$(PROTO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative \
		--go_opt=default_api_level=API_OPAQUE \
		$(PROTO_PATH)/*.proto

# Генерация swagger
gen-swagger: ## Сгенерировать Swagger-документацию (swag init)
	swag init \
		-g $(SERVER_BUILD_DIR)/main.go \
		--parseDependency \
		--parseInternal \
		--exclude ./pkg/api \
		-o docs \
		--parseDepth 3

# Генерация http client
gen-http-client: ## Сгенерировать HTTP-клиент на основе swagger.json
#	oapi-codegen -package client -generate client docs/swagger.json > pkg/client/rest/api_client.gen.go
	mkdir -p $(OPEN_API_OUT)
	swagger generate client -f ./docs/swagger.json -A go-service-template -t $(OPEN_API_OUT)

# Генерирует моки для интерфейсов в указанной папке, см. {project_root}/.mockery.yml конфиг
gen-mocks: ## Сгенерировать моки для интерфейсов (mockery)
	mockery

# Генерирует исходники
gen-sources: ## Сгенерировать динамические исходники проекта (например, таймзоны)
	go run ./cmd/gen-tz/main.go

# Сборка всего с прокидыванием переменных
build: gen-sources gen-proto gen-swagger gen-http-client gen-mocks ## Полная сборка: генерация всего кода + компиляция бинарника
	go build -ldflags \
	"-X '$(MODULE_NAME)/internal/example/config.AppVersion=$(VERSION)' \
	-X '$(MODULE_NAME)/internal/example/config.AppName=forge-go example-service' \
	-X '$(MODULE_NAME)/internal/example/config.AppBuildTime=$(BUILD_TIME)'" \
	-o ./bin/$(SERVER_BINARY_NAME) $(SERVER_BUILD_DIR)/main.go

# Релизная сборка под текущую платформу
build-release: gen-sources gen-proto gen-swagger gen-http-client gen-mocks ## Релизная сборка под текущую платформу
	CGO_ENABLED=0 go build -trimpath -ldflags "$(RELEASE_LDFLAGS)" \
	-o ./bin/$(SERVER_BINARY_NAME)-$(VERSION) $(SERVER_BUILD_DIR)/main.go

# Релизная сборка под Windows x64
build-release-win-x64: gen-sources gen-proto gen-swagger gen-http-client gen-mocks ## Релизная сборка для Windows (amd64)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(RELEASE_LDFLAGS)" \
	-o ./bin/$(SERVER_BINARY_NAME)-$(VERSION)-windows-amd64.exe $(SERVER_BUILD_DIR)/main.go

# Релизная сборка под Linux amd64
build-release-linux-amd64: gen-sources gen-proto gen-swagger gen-http-client gen-mocks ## Релизная сборка для Linux (amd64)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(RELEASE_LDFLAGS)" \
	-o ./bin/$(SERVER_BINARY_NAME)-$(VERSION)-linux-amd64 $(SERVER_BUILD_DIR)/main.go

# Релизная сборка под Linux arm64
build-release-linux-arm64: gen-sources gen-proto gen-swagger gen-http-client gen-mocks ## Релизная сборка для Linux (arm64)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(RELEASE_LDFLAGS)" \
	-o ./bin/$(SERVER_BINARY_NAME)-$(VERSION)-linux-arm64 $(SERVER_BUILD_DIR)/main.go

# Сборка проекта с прокидыванием переменных
build-only: gen-sources gen-proto gen-swagger gen-http-client ## Быстрая сборка: компиляция бинарника (без перегенерации моков)
	go build -ldflags \
	"-X '$(MODULE_NAME)/internal/example/config.AppVersion=$(VERSION)' \
	-X '$(MODULE_NAME)/internal/example/config.AppName=forge-go example-service' \
	-X '$(MODULE_NAME)/internal/example/config.AppBuildTime=$(BUILD_TIME)'" \
	-o ./bin/$(SERVER_BINARY_NAME) $(SERVER_BUILD_DIR)/main.go

# Запуск проекта (сначала соберет, потом запустит)
run: build-only ## Собрать проект и запустить бинарник с локальными флагами (БД, логи)
	./bin/$(SERVER_BINARY_NAME) \
		--app-env "dev" \
		--app-accept-token-issuers "tiny-auth-service" \
		--db-driver "pgx" \
		--db-dsn "postgres://test:password@localhost:5432/test?sslmode=disable&search_path=example_service" \
		--auth-jwt \
		--http-strict \
		--grpc-strict \
		--log-stack-trace-level "error" \
		--log-con-level "info" \
		--log-file-level "info"

run-help: build-only
	./bin/$(SERVER_BINARY_NAME) --help

# Запуск тестов
test: gen-sources gen-proto gen-swagger gen-mocks ## Запустить модульные и интеграционные тесты проекта
	go test -count=1 -v $$(go list ./... | grep -vE "mocks|test.go")
#	go test -race -count=1 -v $$(go list ./... | grep -vE "mocks|test.go")

# Запуск тестов
test-race: gen-sources gen-proto gen-swagger gen-mocks ## Запустить модульные и интеграционные тесты проекта с флагом -race
	go test -race -count=1 -v $$(go list ./... | grep -vE "mocks|test.go")

# Запуск бенчмарков (сюда добавляем все вызовы) или разные параметры под один пакет
bench: gen-sources gen-proto gen-mocks ## Запустить кэш-бенчмарки и утилиты с замером памяти
	go test -bench=BenchmarkManager_FullCycle -benchmem ./pkg/infra/cache/test/...
	go test -bench=. -benchmem ./pkg/utils/...

# Запуск static check
static-check: ## Запустить статический анализ кода (пропуская автогенерируемый pkg/api)
	staticcheck $$(go list ./... | grep -vE "pkg/api|cmd/gen-tz|mocks")

# Запуск линтера golangci-lint
lint: ## Запустить линтер golangci-lint (пропуск internal, pkg/api, cmd/gen-tz)
	golangci-lint run

# Запуск линтера revive
lint-revive: ## Запустить линтер revive (пропуская автогенерируемый код)
	revive -exclude "_test\.go$$" $$(go list ./... | grep -vE "pkg/api|cmd/gen-tz|mocks")

# Очистка бинарников
clean: ## Очистить скомпилированные файлы из папки ./bin
	rm -rf ./bin/*

# обновление зависимостей
update-deps: ## Принудительно обновить и скачать все Go-зависимости проекта
	go get -u -x all

#