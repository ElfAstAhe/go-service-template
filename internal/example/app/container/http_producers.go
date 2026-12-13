package container

import (
	"fmt"
	"net/http"

	"github.com/ElfAstAhe/go-service-template/internal/example/config"
	"github.com/ElfAstAhe/go-service-template/internal/example/domain"
	"github.com/ElfAstAhe/go-service-template/internal/example/facade"
	apphttpchi "github.com/ElfAstAhe/go-service-template/internal/example/transport/rest/chi"
	"github.com/ElfAstAhe/go-service-template/pkg/container"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	pkghttpchi "github.com/ElfAstAhe/go-service-template/pkg/transport/http/chi"
	pkgmware "github.com/ElfAstAhe/go-service-template/pkg/transport/http/middleware"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/hellofresh/health-go/v5"
	"github.com/riandyrn/otelchi"
)

func (hc *HTTPContainer) producerChiRouterOptions() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	readyz, err := container.GetInstance[func() bool](InstanceApplicationReadyz)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceApplicationReadyz), err)
	}
	livez, err := container.GetInstance[func() bool](InstanceApplicationLivez)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceApplicationLivez), err)
	}
	startupz, err := container.GetInstance[func() bool](InstanceApplicationStartupz)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceApplicationStartupz), err)
	}
	testFacadeInst, err := container.GetInstance[facade.Test](InstanceTestFacade)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTestFacade), err)
	}
	test2FacadeInst, err := container.GetInstance[facade.Test2Facade](InstanceTest2Facade)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceTest2Facade), err)
	}
	healthInst, err := container.GetInstance[*health.Health](InstanceHealthMonitoring)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceHealthMonitoring), err)
	}

	// Собираем настройки
	res := []pkghttp.RouterOption[*apphttpchi.RouterOptions]{
		// facades
		apphttpchi.WithRouterTestFacade(testFacadeInst),
		apphttpchi.WithRouterTest2Facade(test2FacadeInst),
		// middleware pipeline (correct order by Google AI :-)
		// 1. Recoverer — самый внешний слой, ловит паники во всех нижних middleware и хендлерах
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](middleware.Recoverer),
		// 2. Идентификация запроса и клиента (до логгера и трассировки)
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.NewDefaultRealIPExtractor().Handler),
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](middleware.RequestID),
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.NewDefaultRequestIDExtractor().Handler),
		// 3. OpenTelemetry Tracing и извлечение TraceID
		pkghttpchi.WithRouterMiddleware[*apphttpchi.RouterOptions](func(r *pkghttpchi.Router) func(http.Handler) http.Handler {
			return otelchi.Middleware(confInst.Telemetry.ServiceName, otelchi.WithChiRoutes(r.Mux()))
		}),
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.NewDefaultTraceIDExtractor().Handler),
		// 4. Метрики и HTTP-логгер (теперь в контексте уже есть request_id, trace_id и real_ip)
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.MetricsMiddleware(pkghttpchi.RoutePatternExtractor)),
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.NewHTTPRequestLogger().Handle),
		// 5. CORS (строго до AuthMiddleware, чтобы preflight OPTIONS проходил без токена)
		// cr.router.Use(cors.Handler(...))
		// 6. Таймауты и сжатие трафика
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](middleware.Timeout(confInst.HTTP.ReadTimeout)),
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.NewCompress(
			pkghttp.MediaTypeApplicationJSON,
			pkghttp.MediaTypeTextPlain,
		).Handle),
		pkghttp.WithRouterMiddleware[*apphttpchi.RouterOptions](pkgmware.NewDecompress(int64(confInst.HTTP.MaxRequestBodySize)).Handle),
		// 7. Аутентификация (извлечение Subject / Guest)
		// ..
		// mounts
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttp.BuildMountStartupz(pkghttp.DefaultMountPathStartupz, startupz)),
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttp.BuildMountLivez(pkghttp.DefaultMountPathLivez, livez)),
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttp.BuildMountReadyz(pkghttp.DefaultMountPathReadyz, readyz)),
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttp.BuildMountStatus(pkghttp.DefaultMountPathStatus, healthInst, domain.RoleAdmin, domain.RoleMonitoring, domain.RoleOps)),
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttp.BuildMountMetrics(pkghttp.DefaultMountPathMetrics, domain.RoleAdmin, domain.RoleMonitoring)),
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttp.BuildMountSwagger(pkghttp.DefaultMountPathSwagger, domain.RoleAdmin, domain.RoleDeveloper)),
		pkghttp.WithRouterMount[*apphttpchi.RouterOptions](pkghttpchi.BuildMountDebug(pkghttp.DefaultMountPathDebug, domain.RoleAdmin, domain.RoleOps)),
		//
		pkghttp.WithRouterMaxRequestBodySize[*apphttpchi.RouterOptions](confInst.HTTP.MaxRequestBodySize),
	}
	// ToDo: implement

	return res, nil
}

//goland:noinspection DuplicatedCode
func (hc *HTTPContainer) providerChiRouter() (any, error) {
	routerOptsInst, err := container.GetInstance[[]http.RouterOption[*apphttpchi.RouterOptions]](InstanceHTTPChiRouterOptions)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: retrieve instance [%s] failed", InstanceHTTPChiRouterOptions), err)
	}

	res, err := apphttpchi.NewRouter(routerOptsInst...)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("producer: create %s failed", InstanceHTTPChiRouter), err)
	}

	return res, nil
}

//goland:noinspection DuplicatedCode
func (hc *HTTPContainer) providerHTTPRunner() (any, error) {
	confInst, err := container.GetInstance[*config.Config](InstanceConfig)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}
	routerInst, err := container.GetInstance[http.Router](InstanceHTTPChiRouter)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), "provider: retrieve instance failed", err)
	}

	runner, err := http.NewRunner(
		http.WithName("main-http-server"),
		http.WithConfig(confInst.HTTP),
		http.WithRouter(routerInst),
	)
	if err != nil {
		return nil, errs.NewContainerError(hc.GetName(), fmt.Sprintf("provider: create %s failed", InstanceHTTPRunner), err)
	}

	return runner, nil
}
