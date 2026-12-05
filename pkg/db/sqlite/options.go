package sqlite

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Значения по умолчанию для параметров пула подключений и PRAGMA-настроек SQLite.
const (
	// DefaultDriverName задаёт имя Pure-Go SQL-драйвера SQLite по умолчанию.
	DefaultDriverName string = "sqlite"
	// DefaultMaxOpenConnections задаёт максимальное количество открытых соединений с БД по умолчанию.
	DefaultMaxOpenConnections int = 8
	// DefaultMaxIdleConnections задаёт максимальное количество простаивающих соединений в пуле по умолчанию.
	DefaultMaxIdleConnections int = 4
	// DefaultConnectionMaxIdleLifeTime задаёт максимальное время жизни простаивающего соединения по умолчанию.
	DefaultConnectionMaxIdleLifeTime time.Duration = 60 * time.Second
	// DefaultConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле по умолчанию.
	DefaultConnectionMaxLifeTime time.Duration = 5 * time.Minute
	// DefaultConnectTimeout задаёт таймаут проверки доступности БД при подключении по умолчанию.
	DefaultConnectTimeout time.Duration = 10 * time.Second
	// DefaultBusyTimeout задаёт время ожидания освобождения блокировки SQLite (PRAGMA busy_timeout) по умолчанию.
	DefaultBusyTimeout time.Duration = 5 * time.Second
	// DefaultJournalMode задаёт режим журналирования SQLite (PRAGMA journal_mode) по умолчанию.
	DefaultJournalMode string = "WAL"
	// DefaultSynchronous задаёт режим синхронизации диска (PRAGMA synchronous) по умолчанию.
	DefaultSynchronous string = "NORMAL"
	// DefaultForeignKeys определяет, включать ли проверку внешних ключей (PRAGMA foreign_keys) по умолчанию.
	DefaultForeignKeys bool = true
)

// Option определяет функциональную опцию для настройки [Options].
type Option func(*Options)

// Options инкапсулирует параметры подключения, PRAGMA-настройки и пула соединений с базой данных SQLite.
type Options struct {
	// DriverName задаёт имя зарегистрированного SQL-драйвера (по умолчанию "sqlite").
	DriverName string
	// DSN задаёт путь к файлу БД или строку подключения SQLite.
	DSN string
	// MaxOpenConnections задаёт максимальное количество одновременно открытых соединений с БД.
	MaxOpenConnections int
	// MaxIdleConnections задаёт максимальное количество простаивающих соединений, удерживаемых в пуле.
	MaxIdleConnections int
	// ConnectionMaxIdleLifeTime задаёт максимальное время, в течение которого соединение может простаивать в пуле.
	ConnectionMaxIdleLifeTime time.Duration
	// ConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле.
	ConnectionMaxLifeTime time.Duration
	// ConnectTimeout задаёт максимальное время ожидания при проверке доступности БД.
	ConnectTimeout time.Duration
	// BusyTimeout задаёт время ожидания разблокировки БД при конкурентном доступе (PRAGMA busy_timeout).
	BusyTimeout time.Duration
	// JournalMode задаёт режим журналирования SQLite (например, "WAL", "DELETE", "MEMORY").
	JournalMode string
	// Synchronous задаёт режим синхронизации записи на диск (например, "OFF", "NORMAL", "FULL", "EXTRA").
	Synchronous string
	// ForeignKeys включает или отключает проверку внешних ключей на каждом соединении (PRAGMA foreign_keys).
	ForeignKeys bool
}

// NewOptions создаёт экземпляр [Options], заполненный значениями по умолчанию.
func NewOptions() *Options {
	return &Options{
		DriverName:                DefaultDriverName,
		MaxOpenConnections:        DefaultMaxOpenConnections,
		MaxIdleConnections:        DefaultMaxIdleConnections,
		ConnectionMaxIdleLifeTime: DefaultConnectionMaxIdleLifeTime,
		ConnectionMaxLifeTime:     DefaultConnectionMaxLifeTime,
		ConnectTimeout:            DefaultConnectTimeout,
		BusyTimeout:               DefaultBusyTimeout,
		JournalMode:               DefaultJournalMode,
		Synchronous:               DefaultSynchronous,
		ForeignKeys:               DefaultForeignKeys,
	}
}

// Validate проверяет корректность параметров подключения, PRAGMA-настроек и пула соединений с SQLite.
func (oo *Options) Validate() error {
	if strings.TrimSpace(oo.DriverName) == "" {
		return errs.NewDalError("Validate", "driver name is required", nil)
	}
	if strings.TrimSpace(oo.DSN) == "" {
		return errs.NewDalError("Validate", "dsn is required", nil)
	}
	if oo.MaxOpenConnections <= 0 {
		return errs.NewDalError("Validate", "max open connections must be greater than 0", nil)
	}
	if oo.MaxIdleConnections < 0 {
		return errs.NewDalError("Validate", "max idle connections must be greater than or equal to 0", nil)
	}
	if oo.MaxIdleConnections > oo.MaxOpenConnections {
		return errs.NewDalError("Validate", "max idle connections must not exceed max open connections", nil)
	}
	if oo.ConnectionMaxIdleLifeTime < 0 {
		return errs.NewDalError("Validate", "connection max idle lifetime must be greater than or equal to 0", nil)
	}
	if oo.ConnectionMaxLifeTime < 0 {
		return errs.NewDalError("Validate", "connection max lifetime must be greater than or equal to 0", nil)
	}
	if oo.ConnectTimeout <= 0 {
		return errs.NewDalError("Validate", "connect timeout must be greater than 0", nil)
	}
	if oo.BusyTimeout < 0 {
		return errs.NewDalError("Validate", "busy timeout must be greater than or equal to 0", nil)
	}
	if strings.TrimSpace(oo.JournalMode) == "" {
		return errs.NewDalError("Validate", "journal mode is required", nil)
	}
	if strings.TrimSpace(oo.Synchronous) == "" {
		return errs.NewDalError("Validate", "synchronous mode is required", nil)
	}

	return nil
}

// ===============================================
// Fluent API
// ===============================================

// WithDriverName задаёт имя SQL-драйвера для подключения к SQLite.
func WithDriverName(name string) Option {
	return func(o *Options) {
		o.DriverName = name
	}
}

// WithDSN задаёт путь к файлу БД или строку подключения (DSN) к SQLite.
func WithDSN(dsn string) Option {
	return func(o *Options) {
		o.DSN = dsn
	}
}

// WithMaxOpenConnections задаёт максимальное количество открытых соединений с БД.
func WithMaxOpenConnections(maxOpenConnections int) Option {
	return func(o *Options) {
		o.MaxOpenConnections = maxOpenConnections
	}
}

// WithMaxIdleConnections задаёт максимальное количество простаивающих соединений в пуле.
func WithMaxIdleConnections(maxIdleConnections int) Option {
	return func(o *Options) {
		o.MaxIdleConnections = maxIdleConnections
	}
}

// WithConnectionMaxIdleLifeTime задаёт максимальное время жизни простаивающего соединения в пуле.
func WithConnectionMaxIdleLifeTime(lifeTime time.Duration) Option {
	return func(o *Options) {
		o.ConnectionMaxIdleLifeTime = lifeTime
	}
}

// WithConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле.
func WithConnectionMaxLifeTime(lifeTime time.Duration) Option {
	return func(o *Options) {
		o.ConnectionMaxLifeTime = lifeTime
	}
}

// WithConnectTimeout задаёт таймаут проверки доступности БД при подключении.
func WithConnectTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.ConnectTimeout = timeout
	}
}

// WithBusyTimeout задаёт время ожидания разблокировки БД при конкурентном доступе (PRAGMA busy_timeout).
func WithBusyTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.BusyTimeout = timeout
	}
}

// WithJournalMode задаёт режим журналирования SQLite (PRAGMA journal_mode).
func WithJournalMode(mode string) Option {
	return func(o *Options) {
		o.JournalMode = mode
	}
}

// WithSynchronous задаёт режим синхронизации записи на диск (PRAGMA synchronous).
func WithSynchronous(mode string) Option {
	return func(o *Options) {
		o.Synchronous = mode
	}
}

// WithForeignKeys включает или отключает проверку внешних ключей на каждом соединении (PRAGMA foreign_keys).
func WithForeignKeys(enabled bool) Option {
	return func(o *Options) {
		o.ForeignKeys = enabled
	}
}
