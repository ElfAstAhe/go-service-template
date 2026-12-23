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

type Test2GetByCodeInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.Test2GetByCode
}

var _ usecase.Test2GetByCode = (*Test2GetByCodeInteractor)(nil)

func NewTest2GetByCodeUseCase(ucName string, next usecase.Test2GetByCode) (*Test2GetByCodeInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &Test2GetByCodeInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Get", ucName),
		next:          next,
	}, nil
}

func (t2c *Test2GetByCodeInteractor) Get(ctx context.Context, code string) (*domain.Test2, error) {
	ucCtx, span := t2c.StartSpan(ctx, t2c.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("paran.code", code),
	)

	res, err := t2c.next.Get(ucCtx, code)
	if err != nil {
		span.AddEvent("Get_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
