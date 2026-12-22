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

type TestGetInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.TestGet
}

var _ usecase.TestGet = (*TestGetInteractor)(nil)

func NewTestGetUseCase(ucName string, next usecase.TestGet) (*TestGetInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &TestGetInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Get", ucName),
		next:          next,
	}, nil
}

//goland:noinspection DuplicatedCode
func (tg *TestGetInteractor) Get(ctx context.Context, id string) (*domain.Test, error) {
	ucCtx, span := tg.StartSpan(ctx, tg.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.id", id),
	)

	res, err := tg.next.Get(ucCtx, id)
	if err != nil {
		span.AddEvent("Get_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
