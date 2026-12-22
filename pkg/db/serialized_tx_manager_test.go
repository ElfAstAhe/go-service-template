package db

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeTxMgr func(context.Context, *TransactionOptions, func(context.Context) error) error

func (f fakeTxMgr) WithinTransaction(ctx context.Context, o *TransactionOptions, fn func(context.Context) error) error {
	return f(ctx, o, fn)
}

func TestSerializedTxManager_SingleWriter(t *testing.T) {
	var cur, peak atomic.Int32
	stm := NewSerializedTxManager(fakeTxMgr(func(ctx context.Context, _ *TransactionOptions, _ func(context.Context) error) error {
		n := cur.Add(1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		time.Sleep(15 * time.Millisecond)
		cur.Add(-1)
		return nil
	}))

	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			assert.NoError(t, stm.WithinTransaction(context.Background(), nil, func(context.Context) error { return nil }))
		})
	}
	wg.Wait()
	require.Equal(t, int32(1), peak.Load())
}

func TestSerializedTxManager_ReadOnlyParallel(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	stm := NewSerializedTxManager(fakeTxMgr(func(ctx context.Context, _ *TransactionOptions, _ func(context.Context) error) error {
		entered <- struct{}{}
		<-release
		return nil
	}))

	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			opts := &TransactionOptions{ReadOnly: true}
			assert.NoError(t, stm.WithinTransaction(context.Background(), opts, func(context.Context) error { return nil }))
		}()
	}

	for range 2 {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("read-only transactions did not run in parallel")
		}
	}
	close(release)
	wg.Wait()
}

func TestSerializedTxManager_ContextCanceled(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	stm := NewSerializedTxManager(fakeTxMgr(func(ctx context.Context, _ *TransactionOptions, _ func(context.Context) error) error {
		close(started)
		<-release
		return nil
	}))

	done := make(chan error, 1)
	go func() {
		done <- stm.WithinTransaction(context.Background(), nil, func(context.Context) error { return nil })
	}()
	<-started

	waitCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := stm.WithinTransaction(waitCtx, nil, func(context.Context) error { return nil })
	require.ErrorIs(t, err, context.DeadlineExceeded)

	close(release)
	require.NoError(t, <-done)

	canceledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	err = stm.WithinTransaction(canceledCtx, nil, func(context.Context) error { return nil })
	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, stm.sem)
}

func TestSerializedTxManager_NestedPropagation(t *testing.T) {
	var calls int
	var stm *SerializedTxManager
	stm = NewSerializedTxManager(fakeTxMgr(func(ctx context.Context, _ *TransactionOptions, fn func(context.Context) error) error {
		calls++
		if fn != nil {
			return fn(ctx)
		}
		return nil
	}))

	err := stm.WithinTransaction(context.Background(), nil, func(ctx context.Context) error {
		txCtx := context.WithValue(ctx, txKey, &sql.Tx{})
		return stm.WithinTransaction(txCtx, nil, nil)
	})
	require.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.Empty(t, stm.sem)
}

func TestSerializedTxManager_ReleaseOnErrorPanicAndNil(t *testing.T) {
	boom := errors.New("boom")
	stmErr := NewSerializedTxManager(fakeTxMgr(func(context.Context, *TransactionOptions, func(context.Context) error) error {
		return boom
	}))
	require.ErrorIs(t, stmErr.WithinTransaction(context.Background(), nil, nil), boom)
	assert.Empty(t, stmErr.sem)

	stmPanic := NewSerializedTxManager(fakeTxMgr(func(context.Context, *TransactionOptions, func(context.Context) error) error {
		panic("unexpected")
	}))
	assert.Panics(t, func() {
		_ = stmPanic.WithinTransaction(context.Background(), nil, nil)
	})
	assert.Empty(t, stmPanic.sem)

	var nilMgr *SerializedTxManager
	require.Error(t, nilMgr.WithinTransaction(context.Background(), nil, nil))
	require.Error(t, NewSerializedTxManager(nil).WithinTransaction(context.Background(), nil, nil))
	//nolint:staticcheck // Проверка явной защиты от nil-контекста
	require.Error(t, stmErr.WithinTransaction(nil, nil, nil))
}
