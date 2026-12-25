package telemetry

import (
    "context"
    "strings"
    "sync"

    "github.com/ElfAstAhe/go-service-template/pkg/container"
    "github.com/ElfAstAhe/go-service-template/pkg/errs"
    "github.com/ElfAstAhe/go-service-template/pkg/utils"
    "go.opentelemetry.io/otel/trace"
)

type Provider struct {
    mu sync.Mutex
    provider trace.TracerProvider
    opts *Options
}

var _ container.ContextCloser = (*Provider)(nil)

func New(ctx context.Context, serviceName string, options ...Option) (*Provider, error) {
    if utils.IsNil(ctx) {
        return nil, errs.NewInvalidArgumentError("ctx", "is required")
    }
    if strings.TrimSpace(serviceName) == "" {
        return nil, errs.NewInvalidArgumentError("serviceName", "cannot be empty")
    }

    opts := NewDefaultOptions()
    for _, option := range options {
        option(opts)
    }
    if err := opts.Validate(); err != nil {
        return nil, errs.NewCommonError("telemetry provider options validation failed", err)
    }

    return &Provider{

    }
}


func (p *Provider) Init(ctx context.Context, serviceName string) error {

}

// Close закрытие провайдера, формт под обобщённый container.ContextCloser и автозакрытие в контейнере
func (p *Provider) Close(ctx context.Context) error {
    if utils.IsNil(p) {
        return nil
    }

    mu.Lock()
    defer mu.Unlock()

    if 

    prov := p.provider
    mu.Unlock()

    if err := shutdown(ctx); err != nil {
        return errs.NewCommonError("telemetry tracer provider shutdown failed", err)
    }

    return nil
}
