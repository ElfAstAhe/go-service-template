package rest

import (
	"net/http"

	_ "github.com/ElfAstAhe/go-service-template/docs"
	"github.com/ElfAstAhe/go-service-template/internal/facade"
	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	pkgmware "github.com/ElfAstAhe/go-service-template/pkg/transport/http/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/hellofresh/health-go/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/riandyrn/otelchi"
	swagh "github.com/swaggo/http-swagger"
)

type AppChiRouter struct {
	router          *chi.Mux
	log             logger.Logger
	config          *transport.HTTPConfig
	telemetryConfig *pkgconf.TelemetryConfig
	health          *health.Health
	livez           pkghttp.LivezFunc
	readyz          pkghttp.ReadyzFunc
	testFacade      facade.Test
	test2Facade     facade.Test2Facade
}

var _ pkghttp.Router = (*AppChiRouter)(nil)

func NewAppChiRouter(
	config *transport.HTTPConfig,
	telemetryConfig *pkgconf.TelemetryConfig,
	health *health.Health,
	livez pkghttp.LivezFunc,
	readyz pkghttp.ReadyzFunc,
	testFacade facade.Test,
	test2Facade facade.Test2Facade,
) *AppChiRouter {
	res := &AppChiRouter{
		router:          chi.NewRouter(),
		log:             logger.GetLogger("chi router"),
		config:          config,
		telemetryConfig: telemetryConfig,
		health:          health,
		livez:           livez,
		readyz:          readyz,
		testFacade:      testFacade,
		test2Facade:     test2Facade,
	}

	// setup middleware
	res.setupMiddleware()

	// mount debug
	res.router.Mount("/debug", middleware.Profiler())
	// mount swagger
	res.router.Mount("/swagger/", swagh.WrapHandler)
	// mount status
	res.router.Mount("/status", res.health.Handler())
	// mount metrics
	res.router.Mount("/metrics", promhttp.Handler())

	// setup routes
	res.setupRoutes()

	return res
}

func (cr *AppChiRouter) GetRouter() http.Handler {
	return cr.router
}

func (cr *AppChiRouter) setupMiddleware() {
	// recoverer
	cr.router.Use(middleware.Recoverer)

	// income/outcome logger
	cr.router.Use(pkgmware.NewHTTPRequestLogger().Handle)

	// tracing
	cr.router.Use(otelchi.Middleware(cr.telemetryConfig.ServiceName, otelchi.WithChiRoutes(cr.router)))
	// metrics
	cr.router.Use(pkgmware.MetricsMiddleware)

	// requestID (chi middleware)
	cr.router.Use(middleware.RequestID)
	// requestID (own implementation)
	cr.router.Use(pkgmware.NewDefaultRequestIDExtractor().Handler)
	// traceID (own implementation)
	cr.router.Use(pkgmware.NewDefaultTraceIDExtractor().Handler)
	// realIP (own implementation)
	cr.router.Use(pkgmware.NewDefaultRealIPExtractor().Handler)

	// realIP
	//cr.router.Use(middleware.RealIP)
	cr.router.Use(pkgmware.NewRealIPExtractor().Handler)

	// timeout
	cr.router.Use(middleware.Timeout(cr.config.ReadTimeout))
	// compress (add any content-types)
	cr.router.Use(pkgmware.NewCompress(
		pkghttp.MediaTypeApplicationJSON,
		pkghttp.MediaTypeTextPlain,
		"plain/text",
	).Handle)
	// decompress
	cr.router.Use(pkgmware.NewDecompress(int64(cr.config.MaxRequestBodySize)).Handle)
	// jwt auth extractor - extract user info from token
	// .. cr.router.Use(appmware.NewAuthExtractorMiddleware(cr.authHelper, cr.jwtHTTPHelper, logger).Handle)
}

func (cr *AppChiRouter) setupRoutes() {
	// liveness check
	cr.router.Get("/livez", cr.getLivez)
	// readiness check
	cr.router.Get("/readyz", cr.getReadyz)

	// api
	cr.router.Route("/api", func(r chi.Router) {
		// test
		r.Route("/test", func(r chi.Router) {
			r.Get("/{id}", cr.getAPITest)
			r.Get("/search", cr.getAPITestSearch)
			r.Get("/", cr.getAPITestList)
			r.Post("/", cr.postAPITest)
			r.Put("/{id}", cr.putAPITest)
			r.Delete("/{id}", cr.deleteAPITest)
		})
		// test2
		r.Route("/test2", func(r chi.Router) {
			r.Get("/{id}", cr.getAPITest2)
			r.Get("/search", cr.getAPITest2Search)
			r.Get("/", cr.getAPITest2List)
			r.Post("/", cr.postAPITest2)
			r.Put("/{id}", cr.putAPITest2)
			r.Delete("/{id}", cr.deleteAPITest2)
		})
	})
}
