package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	pkgdom "github.com/ElfAstAhe/go-service-template/pkg/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

type TestDelete interface {
	Delete(context.Context, string) error
}

type TestDeleteInteractor struct {
	uw   pkgdom.UnitOfWork
	repo domain.TestRepository
}

var _ TestDelete = (*TestDeleteInteractor)(nil)

func NewTestDelete(
	uw pkgdom.UnitOfWork,
	repo domain.TestRepository,
) (*TestDeleteInteractor, error) {
	if utils.IsNil(uw) {
		return nil, errs.NewInvalidArgumentError("uw", "is required")
	}
	if utils.IsNil(repo) {
		return nil, errs.NewInvalidArgumentError("repo", "is required")
	}

	return &TestDeleteInteractor{
		uw:   uw,
		repo: repo,
	}, nil
}

func (td *TestDeleteInteractor) Delete(ctx context.Context, id string) error {
	err := td.uw.Execute(ctx, func(ctx context.Context) error {
		return td.repo.Delete(ctx, id)
	})
	if err != nil {
		if _, ok := errors.AsType[*errs.DalNotFoundError](err); ok {
			return errs.NewBllNotFoundError("TestDeleteInteractor.Delete", "Test", id, err)
		}

		return errs.NewBllError("TestDeleteInteractor.Delete", fmt.Sprintf("delete test model id [%s] failed", id), err)
	}

	return nil
}
