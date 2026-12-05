package mysql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	mysqldriver "github.com/go-sql-driver/mysql"
)

// DriverName default наименование драйвера БД MS SQL
const DriverName string = "mysql"

// ErrCodeDuplicateEntry соответствует коду ошибки MySQL 1062 (ER_DUP_ENTRY — нарушение уникальности).
const ErrCodeDuplicateEntry uint16 = 1062

// DB реализует интерфейсы [db.DB], [db.Executor] и [db.ErrorDecipher],
// предоставляя клиент для работы с базой данных MySQL.
type DB struct {
	db   *sql.DB
	conf *mysqldriver.Config
	opts *Options
}

// Compile-time interface compliance verifications.
var _ db.DB = (*DB)(nil)
var _ db.Executor = (*DB)(nil)
var _ db.ErrorDecipher = (*DB)(nil)

// New создаёт новый экземпляр [DB] и настраивает пул подключений к MySQL с учётом переданных опций.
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

	conf, err := mysqldriver.ParseDSN(opts.DSN)
	if err != nil {
		return nil, errs.NewDalError("New", "failed to parse mysql dsn", err)
	}

	if opts.ConnectTimeout > 0 {
		conf.Timeout = opts.ConnectTimeout
	}
	if opts.ReadTimeout > 0 {
		conf.ReadTimeout = opts.ReadTimeout
	}
	if opts.WriteTimeout > 0 {
		conf.WriteTimeout = opts.WriteTimeout
	}
	conf.ParseTime = opts.ParseTime
	conf.MultiStatements = opts.MultiStatements
	conf.InterpolateParams = opts.InterpolateParams

	connector, err := mysqldriver.NewConnector(conf)
	if err != nil {
		return nil, errs.NewDalError("New", "failed to create mysql connector", err)
	}

	mysqldb := sql.OpenDB(connector)
	mysqldb.SetMaxOpenConns(opts.MaxOpenConnections)
	mysqldb.SetMaxIdleConns(opts.MaxIdleConnections)
	mysqldb.SetConnMaxLifetime(opts.ConnectionMaxLifeTime)
	mysqldb.SetConnMaxIdleTime(opts.ConnectionMaxIdleLifeTime)

	return &DB{
		db:   mysqldb,
		conf: conf,
		opts: opts,
	}, nil
}

// GetDriver возвращает имя используемого SQL-драйвера.
func (m *DB) GetDriver() string {
	return m.opts.DriverName
}

// GetDB возвращает ссылку на управляемый пул соединений [*sql.DB].
func (m *DB) GetDB() *sql.DB {
	return m.db
}

// GetDSN возвращает исходную строку подключения (DSN) к базе данных MySQL.
func (m *DB) GetDSN() string {
	return m.opts.DSN
}

// Close корректно закрывает все активные соединения в пуле MySQL.
func (m *DB) Close() error {
	return m.db.Close()
}

// GetQuerier проверяет наличие активной транзакции в контексте выполнения.
// Возвращает транзакцию, если она активна, иначе возвращает основной пул [*sql.DB].
func (m *DB) GetQuerier(ctx context.Context) db.Querier {
	if tx := db.TxFromContext(ctx); !utils.IsNil(tx) {
		return tx
	}

	return m.db
}

// IsUniqueViolation проверяет, соответствует ли ошибка коду MySQL 1062 (ER_DUP_ENTRY).
func (m *DB) IsUniqueViolation(err error) bool {
	if mysqlErr, ok := errors.AsType[*mysqldriver.MySQLError](err); ok {
		return mysqlErr.Number == ErrCodeDuplicateEntry
	}

	return false
}

// Ping выполняет проверочный запрос для подтверждения доступности базы данных MySQL.
func (m *DB) Ping(ctx context.Context) error {
	if err := m.db.PingContext(ctx); err != nil {
		return errs.NewDalError("DB.Ping", "ping failed", err)
	}

	return nil
}
