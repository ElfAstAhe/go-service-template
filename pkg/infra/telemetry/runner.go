package telemetry

import (
    "context"
    "strings"
    "sync"
    "sync/atomic"

    "github.com/ElfAstAhe/go-service-template/pkg/container"
    "github.com/ElfAstAhe/go-service-template/pkg/errs"
    "github.com/ElfAstAhe/go-service-template/pkg/logger"
)

type Runner struct {
    mu               sync.Mutex
    name             string
    shutdownProvider func(ctx context.Context) error
    opts             *Options
    running          *atomic.Bool
    log              logger.Logger
}

var _ container.Runner = (*Runner)(nil)

func NewRunner(name string, options ...Option) (*Runner, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errs.NewInvalidArgumentError("name", "name cannot be empty")
	}

	opts := NewOptions()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewCommonError("telemetry options validation failed", err)
	}

	res := &Runner{
		name:    name,
		opts:    opts,
		running: new(atomic.Bool),
		log:     logger.GetLogger(name),
	}
	res.running.Store(false)

	return res, nil
}

func (r *Runner) Start(ctx context.Context) error {
	// Использование CAS операции исключает гонки данных при повторных или параллельных вызовах Start
	if !r.running.CompareAndSwap(false, true) {
		return nil
	}

    r.log.Debugf("telemetry runner %s starting", r.name)
    defer r.log.Debugf("telemetry runner %s stopped", r.name)

    r.mu.Lock()
    defer r.mu.Unlock()

}

func (r *Runner) GetName() string {
	return r.name
}

func (r *Runner) Stop(stopCtx context.Context) error {
	if !r.running.CompareAndSwap(true, false) {
		//		return errs.NewCommonError(fmt.Sprintf("worker pool %s not running", bp.GetName()), nil)

		return nil
	}
    r.log.Debugf("telemetry runner %s stopping", r.name)
    defer r.log.Debugf("telemetry runner %s stopped", r.name)

    r.mu.Lock()
    defer r.mu.Unlock()

    if
}

func (r *Runner) IsRunning() bool {
	return r.running.Load()
}
