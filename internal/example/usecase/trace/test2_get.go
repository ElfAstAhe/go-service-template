package trace

import (
	"context"
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/internal/example/usecase"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/telemetry"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type Test2GetInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.Test2Get
}

var _ usecase.Test2Get = (*Test2GetInteractor)(nil)

func NewTest2GetUseCase(ucName string, next usecase.Test2Get) (*Test2GetInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &Test2GetInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Get", ucName),
		next:          next,
	}, nil
}

//goland:noinspection DuplicatedCode
func (t2g *Test2GetInteractor) Get(ctx context.Context, id string) (*domain.Test2, error) {
	ucCtx, span := t2g.StartSpan(ctx, t2g.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.id", id),
	)

	res, err := t2g.next.Get(ucCtx, id)
	if err != nil {
		span.AddEvent("Get_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
