package postgres

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Значения по умолчанию для параметров пула подключений к PostgreSQL.
const (
	// DefaultDriverName задаёт имя SQL-драйвера по умолчанию.
	DefaultDriverName string = "pgx"
	// DefaultMaxOpenConnections задаёт максимальное количество открытых соединений с БД по умолчанию.
	DefaultMaxOpenConnections int = 8
	// DefaultMaxIdleConnections задаёт максимальное количество простаивающих соединений в пуле по умолчанию.
	DefaultMaxIdleConnections int = 4
	// DefaultConnectionMaxIdleLifeTime задаёт максимальное время жизни простаивающего соединения по умолчанию.
	DefaultConnectionMaxIdleLifeTime time.Duration = 60 * time.Second
	// DefaultConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле по умолчанию.
	DefaultConnectionMaxLifeTime time.Duration = 5 * time.Minute
	// DefaultConnectTimeout задаёт таймаут установки соединения с БД по умолчанию.
	DefaultConnectTimeout time.Duration = 30 * time.Second
)

// Option определяет функциональную опцию для настройки [Options].
type Option func(*Options)

// Options инкапсулирует параметры подключения и пула соединений с базой данных PostgreSQL.
type Options struct {
	// DriverName задаёт имя зарегистрированного SQL-драйвера (например, "pgx" или "postgres").
	DriverName string
	// ApplicationName задаёт имя приложения (application_name) для идентификации сессий в pg_stat_activity.
	ApplicationName string
	// DSN задаёт строку подключения (Data Source Name) к базе данных.
	DSN string
	// MaxOpenConnections задаёт максимальное количество одновременно открытых соединений с БД.
	MaxOpenConnections int
	// MaxIdleConnections задаёт максимальное количество простаивающих соединений, удерживаемых в пуле.
	MaxIdleConnections int
	// ConnectionMaxIdleLifeTime задаёт максимальное время, в течение которого соединение может простаивать в пуле.
	ConnectionMaxIdleLifeTime time.Duration
	// ConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле.
	ConnectionMaxLifeTime time.Duration
	// ConnectTimeout задаёт максимальное время ожидания при установке соединения и проверке доступности БД.
	ConnectTimeout time.Duration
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
	}
}

// Validate проверяет корректность параметров подключения и пула соединений с PostgreSQL.
//
//goland:noinspection DuplicatedCode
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

	return nil
}

// ===============================================
// Fluent API
// ===============================================

// WithDriverName задаёт имя SQL-драйвера для подключения к PostgreSQL.
func WithDriverName(name string) Option {
	return func(o *Options) {
		o.DriverName = name
	}
}

// WithDSN задаёт строку подключения (DSN) к базе данных PostgreSQL.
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

// WithConnectTimeout задаёт таймаут установки соединения с БД.
func WithConnectTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.ConnectTimeout = timeout
	}
}

// WithApplicationName задаёт имя приложения (application_name) для идентификации сессий в pg_stat_activity.
func WithApplicationName(appName string) Option {
	return func(o *Options) {
		o.ApplicationName = appName
	}
}

// WithConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле.
func WithConnectionMaxLifeTime(lifeTime time.Duration) Option {
	return func(o *Options) {
		o.ConnectionMaxLifeTime = lifeTime
	}
}
