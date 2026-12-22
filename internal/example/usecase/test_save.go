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

type TestSave interface {
	Save(context.Context, *domain.Test) (*domain.Test, error)
}

type TestSaveInteractor struct {
	uw   pkgdom.UnitOfWork
	repo domain.TestRepository
}

var _ TestSave = (*TestSaveInteractor)(nil)

func NewTestSave(uw pkgdom.UnitOfWork, repo domain.TestRepository) (*TestSaveInteractor, error) {
	if utils.IsNil(uw) {
		return nil, errs.NewInvalidArgumentError("uw", "is required")
	}
	if utils.IsNil(repo) {
		return nil, errs.NewInvalidArgumentError("repo", "is required")
	}

	return &TestSaveInteractor{
		uw:   uw,
		repo: repo,
	}, nil
}

func (ts *TestSaveInteractor) Save(ctx context.Context, model *domain.Test) (*domain.Test, error) {
	var res *domain.Test
	err := ts.uw.Execute(ctx, func(txCtx context.Context) error {
		var txErr error
		if !model.IsExists() {
			res, txErr = ts.repo.Create(txCtx, model)
		} else {
			res, txErr = ts.repo.Change(txCtx, model)
		}
		if txErr != nil {
			return txErr
		}

		return nil
	})
	if err != nil {
		if _, ok := errors.AsType[*errs.DalNotFoundError](err); ok {
			return nil, errs.NewBllNotFoundError("TestSaveUseCase.Save", "Test", model.Code, err)
		}
		if _, ok := errors.AsType[*errs.DalAlreadyExistsError](err); ok {
			return nil, errs.NewBllUniqueError("TestSaveUseCase.Save", "Test", model.Code, err)
		}

		return nil, errs.NewBllError("TestSaveUseCase.Save", fmt.Sprintf("save test model id [%v] failed", model.GetID()), err)
	}

	return res, nil
}
