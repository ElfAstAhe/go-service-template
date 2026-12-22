package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

type TestGet interface {
	Get(ctx context.Context, id string) (*domain.Test, error)
}

type TestGetInteractor struct {
	repo domain.TestRepository
}

var _ TestGet = (*TestGetInteractor)(nil)

func NewTestGet(repo domain.TestRepository) (*TestGetInteractor, error) {
	if utils.IsNil(repo) {
		return nil, errs.NewInvalidArgumentError("repo", "is required")
	}

	return &TestGetInteractor{
		repo: repo,
	}, nil
}

func (tg *TestGetInteractor) Get(ctx context.Context, id string) (*domain.Test, error) {
	res, err := tg.repo.Find(ctx, id)
	if err != nil {
		if _, ok := errors.AsType[*errs.DalNotFoundError](err); ok {
			return nil, errs.NewBllNotFoundError("TestGetInteractor.Get", "Test", id, err)
		}

		return nil, errs.NewBllError("TestGetInteractor.Get", fmt.Sprintf("find test model id [%s] failed", id), err)
	}

	return res, nil
}
