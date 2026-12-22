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

type TestGetByCodeInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.TestGetByCode
}

var _ usecase.TestGetByCode = (*TestGetByCodeInteractor)(nil)

func NewTestGetByCodeUseCase(ucName string, next usecase.TestGetByCode) (*TestGetByCodeInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &TestGetByCodeInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Get", ucName),
		next:          next,
	}, nil
}

func (tc *TestGetByCodeInteractor) Get(ctx context.Context, code string) (*domain.Test, error) {
	ucCtx, span := tc.StartSpan(ctx, tc.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.code", code),
	)

	res, err := tc.next.Get(ucCtx, code)
	if err != nil {
		span.AddEvent("Get_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
