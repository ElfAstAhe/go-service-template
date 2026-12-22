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

type Test2SaveInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.Test2Save
}

var _ usecase.Test2Save = (*Test2SaveInteractor)(nil)

func NewTest2SaveUseCase(ucName string, next usecase.Test2Save) (*Test2SaveInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &Test2SaveInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.List", ucName),
		next:          next,
	}, nil
}

func (t2s *Test2SaveInteractor) Save(ctx context.Context, model *domain.Test2) (*domain.Test2, error) {
	ucCtx, span := t2s.StartSpan(ctx, t2s.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.model.id", model.GetID()),
	)

	res, err := t2s.next.Save(ucCtx, model)
	if err != nil {
		span.AddEvent("Save_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
