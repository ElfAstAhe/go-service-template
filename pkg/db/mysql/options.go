package mysql

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// Значения по умолчанию для параметров пула подключений и драйвера MySQL.
const (
	// DefaultDriverName задаёт имя SQL-драйвера MySQL по умолчанию.
	DefaultDriverName string = "mysql"
	// DefaultMaxOpenConnections задаёт максимальное количество открытых соединений с БД по умолчанию.
	DefaultMaxOpenConnections int = 8
	// DefaultMaxIdleConnections задаёт максимальное количество простаивающих соединений в пуле по умолчанию.
	DefaultMaxIdleConnections int = 4
	// DefaultConnectionMaxIdleLifeTime задаёт максимальное время жизни простаивающего соединения по умолчанию.
	DefaultConnectionMaxIdleLifeTime time.Duration = 60 * time.Second
	// DefaultConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле по умолчанию.
	DefaultConnectionMaxLifeTime time.Duration = 5 * time.Minute
	// DefaultConnectTimeout задаёт таймаут установки TCP-соединения с БД по умолчанию.
	DefaultConnectTimeout time.Duration = 30 * time.Second
	// DefaultReadTimeout задаёт таймаут ожидания чтения ответа от сервера MySQL по умолчанию (0 — без ограничения).
	DefaultReadTimeout time.Duration = 0
	// DefaultWriteTimeout задаёт таймаут ожидания записи запроса в сокет MySQL по умолчанию (0 — без ограничения).
	DefaultWriteTimeout time.Duration = 0
	// DefaultParseTime определяет, преобразовывать ли поля DATE/DATETIME/TIMESTAMP в time.Time по умолчанию.
	DefaultParseTime bool = true
	// DefaultMultiStatements определяет, разрешено ли выполнение нескольких SQL-выражений в одном запросе по умолчанию.
	DefaultMultiStatements bool = false
	// DefaultInterpolateParams определяет, выполнять ли клиентскую подстановку параметров запроса по умолчанию.
	DefaultInterpolateParams bool = true
)

// Option определяет функциональную опцию для настройки [Options].
type Option func(*Options)

// Options инкапсулирует параметры подключения, драйвера и пула соединений с базой данных MySQL.
type Options struct {
	// DriverName задаёт имя зарегистрированного SQL-драйвера (по умолчанию "mysql").
	DriverName string
	// DSN задаёт строку подключения (Data Source Name) к базе данных MySQL.
	DSN string
	// MaxOpenConnections задаёт максимальное количество одновременно открытых соединений с БД.
	MaxOpenConnections int
	// MaxIdleConnections задаёт максимальное количество простаивающих соединений, удерживаемых в пуле.
	MaxIdleConnections int
	// ConnectionMaxIdleLifeTime задаёт максимальное время, в течение которого соединение может простаивать в пуле.
	ConnectionMaxIdleLifeTime time.Duration
	// ConnectionMaxLifeTime задаёт максимальное общее время жизни соединения в пуле.
	ConnectionMaxLifeTime time.Duration
	// ConnectTimeout задаёт максимальное время ожидания при установке TCP-соединения с БД.
	ConnectTimeout time.Duration
	// ReadTimeout задаёт таймаут чтения ответа из сокета (0 — без таймаута).
	ReadTimeout time.Duration
	// WriteTimeout задаёт таймаут записи данных в сокет (0 — без таймаута).
	WriteTimeout time.Duration
	// ParseTime включает автоматический маппинг типов DATE/DATETIME/TIMESTAMP в [time.Time].
	ParseTime bool
	// MultiStatements разрешает выполнение нескольких SQL-инструкций в одном вызове Exec/Query.
	MultiStatements bool
	// InterpolateParams включает подстановку параметров на стороне клиента для сокращения сетевых round-trip.
	InterpolateParams bool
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
		ReadTimeout:               DefaultReadTimeout,
		WriteTimeout:              DefaultWriteTimeout,
		ParseTime:                 DefaultParseTime,
		MultiStatements:           DefaultMultiStatements,
		InterpolateParams:         DefaultInterpolateParams,
	}
}

// Validate проверяет корректность параметров подключения и пула соединений с MySQL.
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
	if oo.ReadTimeout < 0 {
		return errs.NewDalError("Validate", "read timeout must be greater than or equal to 0", nil)
	}
	if oo.WriteTimeout < 0 {
		return errs.NewDalError("Validate", "write timeout must be greater than or equal to 0", nil)
	}

	return nil
}

// ===============================================
// Fluent API
// ===============================================

// WithDriverName задаёт имя SQL-драйвера для подключения к MySQL.
func WithDriverName(name string) Option {
	return func(o *Options) {
		o.DriverName = name
	}
}

// WithDSN задаёт строку подключения (DSN) к базе данных MySQL.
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

// WithConnectTimeout задаёт таймаут установки TCP-соединения с БД.
func WithConnectTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.ConnectTimeout = timeout
	}
}

// WithReadTimeout задаёт таймаут чтения ответа из сокета MySQL.
func WithReadTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.ReadTimeout = timeout
	}
}

// WithWriteTimeout задаёт таймаут записи запроса в сокет MySQL.
func WithWriteTimeout(timeout time.Duration) Option {
	return func(o *Options) {
		o.WriteTimeout = timeout
	}
}

// WithParseTime включает или отключает маппинг DATE/DATETIME/TIMESTAMP в [time.Time].
func WithParseTime(parseTime bool) Option {
	return func(o *Options) {
		o.ParseTime = parseTime
	}
}

// WithMultiStatements включает или отключает выполнение нескольких SQL-выражений в одном запросе.
func WithMultiStatements(multiStatements bool) Option {
	return func(o *Options) {
		o.MultiStatements = multiStatements
	}
}

// WithInterpolateParams включает или отключает клиентскую подстановку параметров запроса.
func WithInterpolateParams(interpolate bool) Option {
	return func(o *Options) {
		o.InterpolateParams = interpolate
	}
}
