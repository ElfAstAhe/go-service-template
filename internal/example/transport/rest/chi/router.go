package chi

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	pkghttpchi "github.com/ElfAstAhe/go-service-template/pkg/transport/http/chi"
	"github.com/go-chi/chi/v5"
)

// Router реализует прикладной HTTP-роутер сервиса-примера, расширяющий базовый [pkgchi.Router]
// регистрацией бизнес-маршрутов на базе прикладных фасадов из [RouterOptions].
type Router struct {
	*pkghttpchi.Router
	opts *RouterOptions
	log  logger.Logger
}

// NewRouter создаёт и инициализирует прикладной HTTP-роутер примера,
// валидирует [RouterOptions] и регистрирует бизнес-маршруты приложения.
func NewRouter(options ...http.RouterOption[*RouterOptions]) (*Router, error) {
	opts := NewRouterOptions()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewTlCommonError("NewRouter", "options validation failed", err)
	}
	base, err := pkghttpchi.NewRouterWithOptions(opts.RouterOptions)
	if err != nil {
		return nil, errs.NewTlCommonError("NewRouter", "base creation failed", err)
	}
	res := &Router{
		Router: base,
		opts:   opts,
		log:    logger.GetLogger("http router"),
	}

	if err := res.init(); err != nil {
		return nil, errs.NewTlCommonError("NewRouter", "initialization failed", err)
	}

	return res, nil
}

func (ar *Router) init() error {
	if err := ar.setupRoutes(); err != nil {
		return err
	}

	return nil
}

func (ar *Router) setupRoutes() error {
	// api
	ar.Mux().Route("/api", func(r chi.Router) {
		// test
		r.Route("/test", func(r chi.Router) {
			r.Get("/{id}", ar.getAPITest)
			r.Get("/search", ar.getAPITestSearch)
			r.Get("/", ar.getAPITestList)
			r.Post("/", ar.postAPITest)
			r.Put("/{id}", ar.putAPITest)
			r.Delete("/{id}", ar.deleteAPITest)
		})
		// test2
		r.Route("/test2", func(r chi.Router) {
			r.Get("/{id}", ar.getAPITest2)
			r.Get("/search", ar.getAPITest2Search)
			r.Get("/", ar.getAPITest2List)
			r.Post("/", ar.postAPITest2)
			r.Put("/{id}", ar.putAPITest2)
			r.Delete("/{id}", ar.deleteAPITest2)
		})
		// secure
		r.Route("/sec", func(r chi.Router) {
			// test2
			r.Route("/test2", func(r chi.Router) {
				r.Get("/{id}", ar.getAPISecTest2)
				r.Get("/search", ar.getAPISecTest2Search)
				r.Get("/", ar.getAPISecTest2List)
				r.Post("/", ar.postAPISecTest2)
				r.Put("/{id}", ar.putAPISecTest2)
				r.Delete("/{id}", ar.deleteAPISecTest2)
			})
		})
	})

	return nil
}
