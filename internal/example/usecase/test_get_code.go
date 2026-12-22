package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

type TestGetByCode interface {
	Get(context.Context, string) (*domain.Test, error)
}

type TestGetByCodeInteractor struct {
	repo domain.TestRepository
}

var _ TestGetByCode = (*TestGetByCodeInteractor)(nil)

func NewTestGetByCode(repo domain.TestRepository) (*TestGetByCodeInteractor, error) {
	if utils.IsNil(repo) {
		return nil, errs.NewInvalidArgumentError("repo", "is required")
	}

	return &TestGetByCodeInteractor{
		repo: repo,
	}, nil
}

func (tgc *TestGetByCodeInteractor) Get(ctx context.Context, code string) (*domain.Test, error) {
	res, err := tgc.repo.FindByCode(ctx, code)
	if err != nil {
		if _, ok := errors.AsType[*errs.DalNotFoundError](err); ok {
			return nil, errs.NewBllNotFoundError("TestGetByCodeInteractor.Get", "Test", code, err)
		}

		return nil, errs.NewBllError("TestGetByCodeInteractor.Get", fmt.Sprintf("find test model code [%s] failed", code), err)
	}

	return res, nil
}
