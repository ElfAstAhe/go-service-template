package usecase

import (
	"context"
	"fmt"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

type TestList interface {
	List(ctx context.Context, limit, offset int) ([]*domain.Test, error)
}

type TestListInteractor struct {
	repo domain.TestRepository
}

var _ TestList = (*TestListInteractor)(nil)

func NewTestList(repo domain.TestRepository) (*TestListInteractor, error) {
	if utils.IsNil(repo) {
		return nil, errs.NewInvalidArgumentError("repo", "is required")
	}

	return &TestListInteractor{
		repo: repo,
	}, nil
}

func (tl *TestListInteractor) List(ctx context.Context, limit, offset int) ([]*domain.Test, error) {
	res, err := tl.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, errs.NewBllError("TestListInteractor.List", fmt.Sprintf("list test data with limit [%v] and offset [%v] failed", limit, offset), err)
	}

	return res, nil
}
