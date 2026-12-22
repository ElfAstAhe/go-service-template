package db

import (
	"context"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// SerializedTxManager декорирует [TransactionManager], гарантируя выполнение
// не более одной пишущей транзакции одновременно (актуально для SQLite).
//
// Вложенные транзакции (Propagation REQUIRED) и транзакции с ReadOnly == true
// пропускаются без захвата слота записи.
type SerializedTxManager struct {
	inner TransactionManager
	sem   chan struct{}
}

// Гарантируем соответствие контракту TransactionManager на этапе компиляции.
var _ TransactionManager = (*SerializedTxManager)(nil)

// NewSerializedTxManager создаёт обёртку над inner с бинарным семафором записи.
func NewSerializedTxManager(inner TransactionManager) *SerializedTxManager {
	return &SerializedTxManager{
		inner: inner,
		sem:   make(chan struct{}, 1),
	}
}

// WithinTransaction сериализует пишущие транзакции с учётом отмены ctx
// и делегирует выполнение базовому [TransactionManager].
func (stm *SerializedTxManager) WithinTransaction(ctx context.Context, opts *TransactionOptions, fn func(ctx context.Context) error) error {
	if utils.IsNil(stm) || utils.IsNil(stm.inner) {
		return errs.NewDalError("SerializedTxManager.WithinTransaction", "inner transaction manager is not initialized", nil)
	}
	if utils.IsNil(ctx) {
		return errs.NewDalError("SerializedTxManager.WithinTransaction", "context must not be nil", nil)
	}

	// Вложенная транзакция уже держит слот внешнего вызова — повторный захват даст deadlock.
	if tx := TxFromContext(ctx); !utils.IsNil(tx) {
		return stm.inner.WithinTransaction(ctx, opts, fn)
	}

	// Читающие транзакции в SQLite (WAL) не конфликтуют между собой и с записью.
	if !utils.IsNil(opts) && opts.ReadOnly {
		return stm.inner.WithinTransaction(ctx, opts, fn)
	}

	// Отсекаем уже отменённый контекст до select, чтобы он случайно не занял свободный слот.
	if err := ctx.Err(); err != nil {
		return errs.NewDalError("SerializedTxManager.WithinTransaction", "acquire write lock canceled", err)
	}

	select {
	case stm.sem <- struct{}{}:
		defer func() { <-stm.sem }()
	case <-ctx.Done():
		return errs.NewDalError("SerializedTxManager.WithinTransaction", "acquire write lock canceled", ctx.Err())
	}

	return stm.inner.WithinTransaction(ctx, opts, fn)
}
