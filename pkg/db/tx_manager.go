package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// Приватный тип ключа контекста полностью исключает коллизии (Context Collision)
// при пробросе транзакции сквозь слои приложения.
type txKeyType struct{}

var txKey = txKeyType{}

// TxManager реализует интерфейс TransactionManager, обеспечивая декларативное,
// потокобезопасное и транзакционное выполнение доменных операций UseCase-слоя.
type TxManager struct {
	db DB // Ссылка на глобальный интерфейс подсистемы СУБД
}

// Гарантируем соответствие контракту TransactionManager на этапе компиляции.
var _ TransactionManager = (*TxManager)(nil)

// NewTxManager — фабричный конструктор менеджера транзакций.
func NewTxManager(db DB) *TxManager {
	return &TxManager{
		db: db,
	}
}

// WithinTransaction оборачивает выполнение прикладной функции fn в ACID-транзакцию СУБД.
// Автоматически управляет вызовами Begin, Commit и Rollback на основе результатов работы функции или паник рантайма.
//
// При вложенном вызове с уже открытой транзакцией в ctx используется семантика REQUIRED:
// повторный BeginTx не выполняется, а переданные opts вложенного вызова игнорируются.
func (tm *TxManager) WithinTransaction(ctx context.Context, opts *TransactionOptions, fn func(ctx context.Context) error) (err error) {
	if utils.IsNil(tm) || utils.IsNil(tm.db) || utils.IsNil(tm.db.GetDB()) {
		return errs.NewDalError("TxManager.WithinTransaction", "db is not initialized", nil)
	}
	if utils.IsNil(ctx) {
		return errs.NewDalError("TxManager.WithinTransaction", "context must not be nil", nil)
	}
	if utils.IsNil(fn) {
		return errs.NewDalError("TxManager.WithinTransaction", "transaction callback must not be nil", nil)
	}

	// Защитный барьер (Propagation): если в контексте уже есть открытая транзакция,
	// повторно BeginTx не вызываем, а прозрачно прокидываем управление дальше.
	if tx := TxFromContext(ctx); !utils.IsNil(tx) {
		return fn(ctx)
	}

	var sqlOpts *sql.TxOptions
	if !utils.IsNil(opts) {
		sqlOpts = &sql.TxOptions{
			Isolation: mapIsolationLevelSQLIsolation(opts.Isolation),
			ReadOnly:  opts.ReadOnly,
		}
	}

	// Инициируем физическое открытие транзакции в пуле соединений СУБД.
	tx, err := tm.db.GetDB().BeginTx(ctx, sqlOpts)
	if err != nil {
		return errs.NewDalError("TxManager.WithinTransaction", "begin transaction failed", err)
	}

	// Автоматическое управление завершением жизненного цикла транзакции.
	defer func() {
		if r := recover(); r != nil {
			// Бизнес-код упал с паникой: откатываем транзакцию и сохраняем стектрейс.
			_ = tx.Rollback()

			var recoveryErr error
			if e, ok := r.(error); ok {
				recoveryErr = errs.NewDalError("TxManager.WithinTransaction", fmt.Sprintf("recovery\n[%s]", debug.Stack()), e)
			} else {
				recoveryErr = errs.NewDalError("TxManager.WithinTransaction", fmt.Sprintf("recovery [%v]\n[%s]", r, debug.Stack()), nil)
			}

			err = errs.NewDalError("TxManager.WithinTransaction", "panic recovery", recoveryErr)
		} else if err != nil {
			// Функция завершилась с ошибкой: откатываем транзакцию.
			// sql.ErrTxDone игнорируем, так как при отмене ctx драйвер мог уже откатить её сам.
			if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
				err = errors.Join(err, errs.NewDalError("TxManager.WithinTransaction", "rollback failed", rbErr))
			}
		} else {
			// Ошибок и паник не было: фиксируем транзакцию.
			if commitErr := tx.Commit(); commitErr != nil {
				err = errs.NewDalError("TxManager.WithinTransaction", "commit failed", commitErr)
			}
		}
	}()

	// Упаковываем указатель на открытую транзакцию в контекст для нижележащих репозиториев.
	txCtx := context.WithValue(ctx, txKey, tx)

	// Передаём управление прикладной логике UseCase.
	err = fn(txCtx)

	return err
}

// TxFromContext извлекает нативный объект *sql.Tx из контекста. Возвращает nil, если вызов происходит вне транзакции.
func TxFromContext(ctx context.Context) *sql.Tx {
	if utils.IsNil(ctx) {
		return nil
	}
	if tx, ok := ctx.Value(txKey).(*sql.Tx); ok {
		return tx
	}

	return nil
}

// mapIsolationLevelSQLIsolation транслирует агностичные уровни изоляции фреймворка в системные константы database/sql.
func mapIsolationLevelSQLIsolation(level IsolationLevel) sql.IsolationLevel {
	switch level {
	case LevelReadCommitted:
		return sql.LevelReadCommitted
	case LevelRepeatableRead:
		return sql.LevelRepeatableRead
	case LevelSerializable:
		return sql.LevelSerializable
	default:
		return sql.LevelDefault
	}
}
