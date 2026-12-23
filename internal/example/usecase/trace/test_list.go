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

type TestListInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.TestList
}

var _ usecase.TestList = (*TestListInteractor)(nil)

func NewTestListUseCase(ucName string, next usecase.TestList) (*TestListInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &TestListInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.List", ucName),
		next:          next,
	}, nil
}

//goland:noinspection DuplicatedCode
func (tl *TestListInteractor) List(ctx context.Context, limit, offset int) ([]*domain.Test, error) {
	ucCtx, span := tl.StartSpan(ctx, tl.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.Int("param.limit", limit),
		attribute.Int("param.offset", offset),
	)

	res, err := tl.next.List(ucCtx, limit, offset)
	if err != nil {
		span.AddEvent("List_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return res, err
}
