# ADR-0104: Архитектура и рефакторинг транспортного gRPC-слоя (`pkg/transport/grpc`)

* **Статус:** Принято (к реализации)
* **Дата:** 2026-12-15
* **Контекст / Проект:** `forge-go` (ранее `go-service-template`)
* **Связанные решения:** ADR-0001 (Конфигурации), ADR-0002 (HTTP-транспорт)

## Контекст и проблема

Текущая реализация `pkg/transport/grpc` обладает рядом архитектурных недостатков, нарушающих модульность фреймворка `forge-go` и расходящихся с обновлённым HTTP-транспортом (`ADR-0002`):
1. **Жёсткая связность с пакетом конфигураций:** `Runner` и фабрика сервера напрямую зависят от структур `pkg/config/transport.GRPCConfig` и констант окружения `pkg/config.AppEnvProduction`, что создаёт лишние зависимости между транспортным слоем и загрузчиком конфигов.
2. **Жёстко зашитый конвейер интерсепторов и телеметрии:** цепочки `UnaryServerInterceptor`, `StreamServerInterceptor`, обработчик паник и `otelgrpc.NewServerHandler()` захардкожены внутри приватного метода `defaultServerProducer`, что лишает сервисы возможности гибко настраивать порядок интерсепторов, добавлять аутентификацию/RBAC или кастомные `stats.Handler`.
3. **Отсутствие поддержки TLS и расширений опций:** в текущей реализации отсутствует штатная конфигурация TLS-сертификатов (`credentials.NewServerTLSFromFile`), а опции привязаны напрямую к `Runner` без поддержки наследования на уровне приложения.
4. **Несогласованность API с HTTP-транспортом:** публичный интерфейс создания и запуска gRPC-раннера отличается от `pkg/transport/http`, что усложняет унификацию сборки в микросервисах.

## Принятые решения

### 1. Унификация конфигурации по модели HTTP-транспорта (SRP + Generics `Holder`)
Конфигурация gRPC-слоя разделяется на три изолированные структуры с валидацией (`Validate() error`) и интерфейсами-держателями (`Holder`) для расширения на уровне прикладных сервисов:
* **`ServerOptions` (`ServerOptionsHolder`):**
  * Сетевые параметры и лимиты: `Address`, `ConnectionTimeout`, `MaxRecvMsgSize`, `MaxSendMsgSize`.
  * Политики поддержания соединений: `KeepaliveParams` (`keepalive.ServerParameters`) и `KeepaliveEnforcementPolicy` (`*keepalive.EnforcementPolicy`).
  * Конвейер обработки и телеметрии: `StatsHandlers []stats.Handler` (включая `otelgrpc.NewServerHandler`), `UnaryInterceptors []grpc.UnaryServerInterceptor`, `StreamInterceptors []grpc.StreamServerInterceptor`, а также `NativeOptions []grpc.ServerOption` для низкоуровневой настройки `grpc.Server`.
  * Регистрация сервисов и системных расширений: `ServiceRegister` (обязательная функция привязки protobuf-сервисов), `EnableReflection` (явный флаг вместо проверки `env != prod`), `EnableHealthCheck` (опциональная регистрация `grpc_health_v1`).
* **`ServerLaunchOptions` (`ServerLaunchOptionsHolder`):**
  * Параметры безопасности соединения (`Secure`, `CertificatePath`, `PrivateKeyPath`) и метаданные логирования (`AddressInfo`, `RunnerInfo`).
* **`RunnerOptions[T ServerOptionsHolder]`:**
  * Координация жизненного цикла: `Name`, `ServerProducer`, `ServerLauncher`, `ShutdownTimeout`, `ServerOptions`, `LaunchOptions`.

### 2. Разделение создания `grpc.Server` (`ServerFactory`) и запуска сокета (`ServerLaunch`)
* Приватные методы `defaultServerProducer` и `defaultServerLauncher` заменяются на экспортируемые функции `ServerFactory` и `ServerLaunch` (по аналогии с `pkg/transport/http`), что позволяет переиспользовать их и подменять в юнит-тестах.
* **Учёт специфики TLS в `grpc-go`:** в отличие от `net/http`, где TLS применяется при `ListenAndServeTLS`, в `grpc-go` транспортные учётные данные (`grpc.Creds`) передаются при конструировании `grpc.NewServer(...)`. Поэтому `ServerFactory` принимает оба набора опций (`*ServerOptions` и `*ServerLaunchOptions`) и при `Secure == true` загружает TLS-сертификаты (`credentials.NewServerTLSFromFile`) до инициализации `grpc.Server`.
* Регистрация protobuf-сервисов (`ServiceRegister`), `reflection` и `grpc_health_v1` выполняется в `ServerFactory` (либо на этапе подготовки до `Serve`) до публикации ссылки на сервер.

### 3. Декларативная сборка конвейера интерсепторов и телеметрии
* Из ядра `pkg/transport/grpc` удаляется жёсткая привязка к конкретным интерсепторам логирования, трассировки и recovery.
* Предоставляются готовые фабрики/хелперы стандартных интерсепторов (в `pkg/transport/grpc/interceptors`), которые приложение декларативно передаёт через `WithServerUnaryInterceptors(...)`, `WithServerStreamInterceptors(...)` и `WithServerStatsHandlers(...)` в нужном порядке:
  1. `StatsHandler` (`otelgrpc.NewServerHandler`) — трассировка и OpenTelemetry-метрики на уровне RPC-потока;
  2. `Recovery` (перехват паник с преобразованием в `codes.Internal`);
  3. Извлечение метаданных (`RealIP`, `RequestID`, `TraceID`);
  4. Метрики и структурированное логирование запросов;
  5. Аутентификация (`AuthInterceptor`) и авторизация (`RBAC`).

### 4. Потокобезопасный `Runner[T]` с гарантированным Graceful Shutdown
* Сохраняется и унифицируется механизм управления состоянием на базе `atomic.Bool` и `sync.Mutex`.
* Метод `Stop(ctx)` выполняет `GracefulStop()` в отдельной горутине и гарантирует принудительное закрытие через `Stop()` при истечении `ShutdownTimeout` или отмене родительского контекста.

## Последствия и компромиссы

### Положительные:
* **Единый Developer Experience (DX):** настройка и запуск HTTP- и gRPC-раннеров в `forge-go` становятся симметричными и предсказуемыми.
* **Отсутствие циклических и лишних зависимостей:** `pkg/transport/grpc` полностью отвязывается от пакета `pkg/config`.
* **Полный контроль над интерсепторами и TLS:** сервисы могут гибко управлять составом и порядком интерсепторов, включать mTLS/TLS и управлять `reflection` через конфигурацию.

### Компромиссы и ограничения:
* **Увеличение объёма бойлерплейта при сборке:** как и в `ADR-0002`, использование дженериков `WithServer...[T]` требует явного указания типа-держателя при конфигурации раннера.
* **Необходимость обновления `example-service`:** после рефакторинга потребуется обновить `gRPCContainer` и `GRPCConfig` в примере приложения под новый API.