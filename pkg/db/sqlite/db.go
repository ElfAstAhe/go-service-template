package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// DriverName default наименование дравера БД SQLite
const DriverName string = "sqlite"

// DB реализует интерфейсы [db.DB], [db.Executor] и [db.ErrorDecipher],
// предоставляя клиент для работы с базой данных SQLite на базе Pure Go драйвера.
type DB struct {
	db          *sql.DB
	opts        *Options
	enrichedDSN string
}

// Compile-time interface compliance verifications.
var _ db.DB = (*DB)(nil)
var _ db.Executor = (*DB)(nil)
var _ db.ErrorDecipher = (*DB)(nil)

// New создаёт новый экземпляр [DB] и настраивает пул подключений к SQLite с учётом переданных опций.
func New(options ...Option) (*DB, error) {
	if len(options) == 0 {
		return nil, errs.NewDalError("New", "options is required", nil)
	}

	opts := NewOptions()
	for _, option := range options {
		if option != nil {
			option(opts)
		}
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewDalError("New", "failed to validate options", err)
	}

	enrichedDSN, err := buildDSN(opts)
	if err != nil {
		return nil, errs.NewDalError("New", "failed to build sqlite dsn", err)
	}

	sqlDB, err := sql.Open(opts.DriverName, enrichedDSN)
	if err != nil {
		return nil, errs.NewDalError("New", "failed to open sqlite connection", err)
	}

	sqlDB.SetMaxOpenConns(opts.MaxOpenConnections)
	sqlDB.SetMaxIdleConns(opts.MaxIdleConnections)
	sqlDB.SetConnMaxLifetime(opts.ConnectionMaxLifeTime)
	sqlDB.SetConnMaxIdleTime(opts.ConnectionMaxIdleLifeTime)

	return &DB{
		db:          sqlDB,
		opts:        opts,
		enrichedDSN: enrichedDSN,
	}, nil
}

// GetDriver возвращает имя используемого SQL-драйвера.
func (s *DB) GetDriver() string {
	return s.opts.DriverName
}

// GetDB возвращает ссылку на управляемый пул соединений [*sql.DB].
func (s *DB) GetDB() *sql.DB {
	return s.db
}

// GetDSN возвращает итоговую строку подключения (DSN), переданную драйверу SQLite.
func (s *DB) GetDSN() string {
	return s.enrichedDSN
}

// Close корректно закрывает все активные соединения в пуле SQLite.
func (s *DB) Close() error {
	return s.db.Close()
}

// GetQuerier проверяет наличие активной транзакции в контексте выполнения.
// Возвращает транзакцию, если она активна, иначе возвращает основной пул [*sql.DB].
func (s *DB) GetQuerier(ctx context.Context) db.Querier {
	if tx := db.TxFromContext(ctx); !utils.IsNil(tx) {
		return tx
	}

	return s.db
}

// IsUniqueViolation проверяет, соответствует ли ошибка нарушению ограничения уникальности
// (SQLITE_CONSTRAINT_UNIQUE) или первичного ключа (SQLITE_CONSTRAINT_PRIMARYKEY) в SQLite.
func (s *DB) IsUniqueViolation(err error) bool {
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		code := sqliteErr.Code()
		return code == sqlite3.SQLITE_CONSTRAINT_UNIQUE || code == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
	}

	return false
}

// Ping выполняет проверочный запрос для подтверждения доступности базы данных SQLite.
func (s *DB) Ping(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return errs.NewDalError("DB.Ping", "ping failed", err)
	}

	return nil
}

// buildDSN обогащает строку подключения SQLite параметрами _pragma для каждого соединения пула.
func buildDSN(opts *Options) (string, error) {
	rawDSN := strings.TrimSpace(opts.DSN)
	// Если передано чистое :memory: при нескольких соединениях в пуле, переводим в shared cache,
	// иначе каждое соединение в пуле создаст свою изолированную базу в памяти.
	if rawDSN == ":memory:" && opts.MaxOpenConnections > 1 {
		rawDSN = "file::memory:?cache=shared"
	}

	basePart, rawQuery, hasQuery := strings.Cut(rawDSN, "?")
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", err
	}

	existingPragmas := make(map[string]struct{})
	for _, p := range query["_pragma"] {
		if name, _, ok := strings.Cut(p, "("); ok {
			existingPragmas[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
		}
	}

	addPragma := func(name, value string) {
		if _, exists := existingPragmas[strings.ToLower(name)]; !exists {
			query.Add("_pragma", fmt.Sprintf("%s(%s)", name, value))
		}
	}

	if opts.BusyTimeout > 0 {
		addPragma("busy_timeout", fmt.Sprintf("%d", opts.BusyTimeout.Milliseconds()))
	}
	if mode := strings.TrimSpace(opts.JournalMode); mode != "" {
		addPragma("journal_mode", mode)
	}
	if syncMode := strings.TrimSpace(opts.Synchronous); syncMode != "" {
		addPragma("synchronous", syncMode)
	}
	if opts.ForeignKeys {
		addPragma("foreign_keys", "ON")
	} else {
		addPragma("foreign_keys", "OFF")
	}

	encodedQuery := query.Encode()
	if !hasQuery && encodedQuery == "" {
		return basePart, nil
	}

	return basePart + "?" + encodedQuery, nil
}
