package chi

import (
	"github.com/ElfAstAhe/go-service-template/internal/example/facade"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// RouterOptions инкапсулирует базовые параметры HTTP-роутера [http.RouterOptions]
// и прикладные фасады бизнес-логики для регистрации REST-маршрутов примера.
type RouterOptions struct {
	*http.RouterOptions
	TestFacade  facade.Test
	Test2Facade facade.Test2Facade
	Test2Secure facade.Test2Facade
}

var _ http.RouterOptionsHolder = (*RouterOptions)(nil)

// NewRouterOptions возвращает экземпляр [RouterOptions] с проинициализированными базовыми опциями [http.NewRouterOptions].
func NewRouterOptions() *RouterOptions {
	return &RouterOptions{
		RouterOptions: http.NewRouterOptions(),
	}
}

// Validate проверяет согласованность базовых параметров роутера и наличие обязательных прикладных фасадов.
func (ro *RouterOptions) Validate() error {
	if utils.IsNil(ro) {
		return errs.NewInvalidArgumentError("routerOptions", "is nil")
	}
	if err := ro.RouterOptions.Validate(); err != nil {
		return errs.NewInvalidArgumentErrorChain("base", "validation failed", err)
	}
	if utils.IsNil(ro.TestFacade) {
		return errs.NewInvalidArgumentError("test facade", "is nil")
	}
	if utils.IsNil(ro.Test2Facade) {
		return errs.NewInvalidArgumentError("test2 facade", "is nil")
	}
	if utils.IsNil(ro.Test2Secure) {
		return errs.NewInvalidArgumentError("test2 secure facade", "is nil")
	}

	return nil
}

// WithRouterTestFacade задаёт прикладной фасад [facade.Test] для обработчиков роутера.
func WithRouterTestFacade(testFacade facade.Test) http.RouterOption[*RouterOptions] {
	return func(opts *RouterOptions) {
		opts.TestFacade = testFacade
	}
}

// WithRouterTest2Facade задаёт прикладной фасад [facade.Test2] для обработчиков роутера.
func WithRouterTest2Facade(test2Facade facade.Test2Facade) http.RouterOption[*RouterOptions] {
	return func(opts *RouterOptions) {
		opts.Test2Facade = test2Facade
	}
}

func WithRouterTest2FacadeRBAC(test2Facade facade.Test2Facade) http.RouterOption[*RouterOptions] {
	return func(opts *RouterOptions) {
		opts.Test2Secure = test2Facade
	}
}
