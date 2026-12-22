package rbac

import (
	"context"

	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/internal/example/facade"
	"github.com/ElfAstAhe/go-service-template/internal/example/facade/dto"
	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

type Test2 struct {
	next facade.Test2Facade
}

var _ facade.Test2Facade = (*Test2)(nil)

func NewTest2(next facade.Test2Facade) *Test2 {
	return &Test2{
		next: next,
	}
}

func (t2 *Test2) Get(ctx context.Context, id string) (*dto.Test2, error) {
	subj, err := auth.FromContext(ctx)
	if err != nil {
		return nil, errs.NewBllForbiddenError("Test2.Get", "retrieve subject failed", err)
	}
	if subj.HasAnyRole(domain.RoleUser, domain.RoleAdmin) {
		return t2.next.Get(ctx, id)
	}

	return nil, errs.NewBllForbiddenError("Test2.Get", "access denied", nil)
}

func (t2 *Test2) GetByCode(ctx context.Context, code string) (*dto.Test2, error) {
	subj, err := auth.FromContext(ctx)
	if err != nil {
		return nil, errs.NewBllForbiddenError("Test2.GetByCode", "retrieve subject failed", err)
	}
	if subj.HasAnyRole(domain.RoleUser, domain.RoleAdmin) {
		return t2.next.GetByCode(ctx, code)
	}

	return nil, errs.NewBllForbiddenError("Test2.GetByCode", "access denied", nil)
}

func (t2 *Test2) List(ctx context.Context, limit int, offset int) ([]*dto.Test2, error) {
	subj, err := auth.FromContext(ctx)
	if err != nil {
		return nil, errs.NewBllForbiddenError("Test2.List", "retrieve subject failed", err)
	}
	if subj.HasAnyRole(domain.RoleUser, domain.RoleAdmin) {
		return t2.next.List(ctx, limit, offset)
	}

	return nil, errs.NewBllForbiddenError("Test2.List", "access denied", nil)
}

func (t2 *Test2) Create(ctx context.Context, inst *dto.Test2) (*dto.Test2, error) {
	subj, err := auth.FromContext(ctx)
	if err != nil {
		return nil, errs.NewBllForbiddenError("Test2.Create", "retrieve subject failed", err)
	}
	if subj.HasAnyRole(domain.RoleUser, domain.RoleAdmin) {
		return t2.next.Create(ctx, inst)
	}

	return nil, errs.NewBllForbiddenError("Test2.Create", "access denied", nil)
}

func (t2 *Test2) Change(ctx context.Context, id string, inst *dto.Test2) (*dto.Test2, error) {
	subj, err := auth.FromContext(ctx)
	if err != nil {
		return nil, errs.NewBllForbiddenError("Test2.Change", "retrieve subject failed", err)
	}
	if subj.HasAnyRole(domain.RoleUser, domain.RoleAdmin) {
		return t2.next.Change(ctx, id, inst)
	}

	return nil, errs.NewBllForbiddenError("Test2.Change", "access denied", nil)
}

func (t2 *Test2) Delete(ctx context.Context, id string) error {
	subj, err := auth.FromContext(ctx)
	if err != nil {
		return errs.NewBllForbiddenError("Test2.Delete", "retrieve subject failed", err)
	}
	if subj.HasAnyRole(domain.RoleUser, domain.RoleAdmin) {
		return t2.next.Delete(ctx, id)
	}

	return errs.NewBllForbiddenError("Test2.Delete", "access denied", nil)
}
