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

type Test2ListInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.Test2List
}

var _ usecase.Test2List = (*Test2ListInteractor)(nil)

func NewTest2ListUseCase(ucName string, next usecase.Test2List) (*Test2ListInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &Test2ListInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.List", ucName),
		next:          next,
	}, nil
}

func (t2l *Test2ListInteractor) List(ctx context.Context, limit int, offset int) ([]*domain.Test2, error) {
	ucCtx, span := t2l.StartSpan(ctx, t2l.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.Int("param.limit", limit),
		attribute.Int("param.offset", offset),
	)

	res, err := t2l.next.List(ucCtx, limit, offset)
	if err != nil {
		span.AddEvent("List_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
