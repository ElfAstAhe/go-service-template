package chi

import (
	"net/http"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/go-chi/chi/v5"
)

type Router struct {
	router *chi.Mux
	log    logger.Logger
	opts   *pkghttp.RouterOptions
}

var _ pkghttp.Router = (*Router)(nil)

func NewRouter(options ...pkghttp.RouterOption[*pkghttp.RouterOptions]) (*Router, error) {
	opts := pkghttp.NewRouterOptions()
	for _, option := range options {
		option(opts)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewTlCommonError("NewRouter", "options validation failed", err)
	}

	res := &Router{
		router: chi.NewRouter(),
		log:    logger.GetLogger("chi router"),
		opts:   opts,
	}

	if err := res.init(); err != nil {
		return nil, errs.NewTlCommonError("NewRouter", "router initialization failed", err)
	}

	return res, nil
}

func (r *Router) GetRouter() http.Handler {
	return r.router
}

func (r *Router) init() error {
	// middleware
	if err := r.setupNiddleware(); err != nil {
		return errs.NewTlCommonError("Router.init", "set up middleware failed", err)
	}

	// mounts
	if err := r.setupMounts(); err != nil {
		return errs.NewTlCommonError("Router.init", "setup mounts failed", err)
	}

	// routes

	return nil
}
