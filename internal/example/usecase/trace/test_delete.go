package trace

import (
	"context"
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/internal/example/usecase"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/infra/telemetry"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type TestDeleteInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.TestDelete
}

var _ usecase.TestDelete = (*TestDeleteInteractor)(nil)

func NewTestDeleteUseCase(ucName string, next usecase.TestDelete) (*TestDeleteInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "is required")
	}

	return &TestDeleteInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Delete", ucName),
		next:          next,
	}, nil
}

//goland:noinspection DuplicatedCode
func (td *TestDeleteInteractor) Delete(ctx context.Context, id string) error {
	ucCtx, span := td.StartSpan(ctx, td.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.id", id),
	)

	err := td.next.Delete(ucCtx, id)
	if err != nil {
		span.AddEvent("Delete_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return err
}
