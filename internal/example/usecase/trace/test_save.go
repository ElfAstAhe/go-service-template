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

type TestSaveInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.TestSave
}

var _ usecase.TestSave = (*TestSaveInteractor)(nil)

func NewTestSaveUseCase(ucName string, next usecase.TestSave) (*TestSaveInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &TestSaveInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Save", ucName),
		next:          next,
	}, nil
}

func (ts *TestSaveInteractor) Save(ctx context.Context, model *domain.Test) (*domain.Test, error) {
	ucCtx, span := ts.StartSpan(ctx, ts.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.model.id", model.GetID()),
	)

	res, err := ts.next.Save(ucCtx, model)
	if err != nil {
		span.AddEvent("Save_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
