package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

// DriverName defines the default SQL driver name registered by the jackc/pgx/v5/stdlib package.
const DriverName = "pgx"

// DB implements [db.DB], [db.Executor], and [db.ErrorDecipher] interfaces,
// serving as a production-grade relational database client for PostgreSQL.
// Wraps standard [sql.DB] handle fortified with pgx driver configurations under the hood.
type DB struct {
	db   *sql.DB
	conf *pgx.ConnConfig
	opts *Options
}

// Compile-time interface compliance verifications.
var (
	_ db.DB            = (*DB)(nil)
	_ db.Executor      = (*DB)(nil)
	_ db.ErrorDecipher = (*DB)(nil)
)

// New initializes and configures a new PostgreSQL [DB] connection pool using the provided [Option] functions.
//
// It validates the resulting [Options], parses the DSN into a [pgx.ConnConfig], applies runtime
// parameters (such as connect_timeout and application_name), and configures connection pool limits
// on the underlying [sql.DB] instance.
//
// Note: New does not establish a physical network connection immediately; call [DB.Ping] to verify
// database reachability.
func New(options ...Option) (*DB, error) {
	if len(options) == 0 {
		return nil, errs.NewDalError("New", "options is required", nil)
	}
	// options
	opts := NewOptions()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewDalError("New", "failed to validate options", err)
	}
	// pg config
	conf, err := pgx.ParseConfig(opts.DSN)
	if err != nil {
		return nil, errs.NewDalError("New", "failed to parse config", err)
	}
	// setup
	if opts.ConnectTimeout > 0 {
		conf.ConnectTimeout = opts.ConnectTimeout
	}
	if appName := strings.TrimSpace(opts.ApplicationName); appName != "" {
		if _, exists := conf.RuntimeParams["application_name"]; !exists {
			conf.RuntimeParams["application_name"] = appName
		}
	}
	// create connection
	pg := stdlib.OpenDB(*conf)
	// setup connection
	pg.SetMaxOpenConns(opts.MaxOpenConnections)
	pg.SetMaxIdleConns(opts.MaxIdleConnections)
	pg.SetConnMaxLifetime(opts.ConnectionMaxLifeTime)
	pg.SetConnMaxIdleTime(opts.ConnectionMaxIdleLifeTime)

	return &DB{
		db:   pg,
		conf: conf,
		opts: opts,
	}, nil
}

// GetDriver extracts the configuration string identifying the underlying sql driver name.
func (pg *DB) GetDriver() string {
	return pg.opts.DriverName
}

// GetDB yields a direct reference to the managed underlying [*sql.DB] connection pool handler.
func (pg *DB) GetDB() *sql.DB {
	return pg.db
}

// GetDSN extracts the active Data Source Name string used to authenticate connection sockets.
func (pg *DB) GetDSN() string {
	return pg.opts.DSN
}

// Close gracefully terminates all active network connections present in the database pool.
func (pg *DB) Close() error {
	return pg.db.Close()
}

// GetQuerier inspects the execution context to determine if a context-bound transaction is active.
// Returns an active transaction handle if present; otherwise, falls back to the standard non-transactional db pool.
func (pg *DB) GetQuerier(ctx context.Context) db.Querier {
	if tx := db.TxFromContext(ctx); !utils.IsNil(tx) {
		return tx
	}

	return pg.db
}

// IsUniqueViolation unwraps the generic error state to evaluate if it corresponds to PostgreSQL code 23505.
func (pg *DB) IsUniqueViolation(err error) bool {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code == "23505" // Code 23505 identifies unique_violation state in PostgreSQL
	}

	return false
}

// Ping executes a validation round-trip payload to confirm the server is reachable and active.
func (pg *DB) Ping(ctx context.Context) error {
	err := pg.db.PingContext(ctx)
	if err != nil {
		return errs.NewDalError("DB.Ping", "ping failed", err)
	}

	return nil
}

// Opts returns the effective [Options] configuration used to initialize this [DB] instance.
func (pg *DB) Opts() *Options {
	return pg.opts
}
