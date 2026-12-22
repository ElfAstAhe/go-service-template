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

type Test2DeleteInteractor struct {
	*telemetry.BaseTelemetry
	spanName string
	next     usecase.Test2Delete
}

var _ usecase.Test2Delete = (*Test2DeleteInteractor)(nil)

func NewTest2DeleteUseCase(ucName string, next usecase.Test2Delete) (*Test2DeleteInteractor, error) {
	if strings.TrimSpace(ucName) == "" {
		return nil, errs.NewInvalidArgumentError("ucName", "cannot be empty")
	}
	if utils.IsNil(next) {
		return nil, errs.NewInvalidArgumentError("next", "cannot be nil")
	}

	return &Test2DeleteInteractor{
		BaseTelemetry: telemetry.NewBaseTelemetry(ucName),
		spanName:      fmt.Sprintf("%s.Delete", ucName),
		next:          next,
	}, nil
}

//goland:noinspection DuplicatedCode
func (t2d *Test2DeleteInteractor) Delete(ctx context.Context, id string) error {
	ucCtx, span := t2d.StartSpan(ctx, t2d.spanName)
	defer span.End()

	span.SetAttributes(
		attribute.String("param.id", id),
	)

	err := t2d.next.Delete(ucCtx, id)
	if err != nil {
		span.AddEvent("Delete_failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	return err
}
