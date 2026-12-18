package http

import (
	"net/http"
	"slices"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/hellofresh/health-go/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swagh "github.com/swaggo/http-swagger"
)

// Предустановленные пути системных эндпоинтов роутера по умолчанию.
const (
	// DefaultMountPathDebug определяет базовый путь монтирования профилировщика Go (pprof).
	DefaultMountPathDebug string = "/debug"

	// DefaultMountPathSwagger определяет базовый путь монтирования пользовательского интерфейса Swagger / OpenAPI.
	DefaultMountPathSwagger string = "/swagger"

	// DefaultMountPathStatus определяет базовый путь монтирования агрегатора проверок состояния сервиса (health checks).
	DefaultMountPathStatus string = "/status"

	// DefaultMountPathMetrics определяет базовый путь монтирования эндпоинта сбора Prometheus-метрик.
	DefaultMountPathMetrics string = "/metrics"

	// DefaultMountPathStartupz определяет базовый путь монтирования пробы завершения старта сервиса (Startup Probe).
	DefaultMountPathStartupz string = "/startupz"

	// DefaultMountPathLivez определяет базовый путь монтирования пробы жизнеспособности процесса (Liveness Probe).
	DefaultMountPathLivez string = "/livez"

	// DefaultMountPathReadyz определяет базовый путь монтирования пробы готовности к приёму трафика (Readiness Probe).
	DefaultMountPathReadyz string = "/readyz"
)

// Предустановленные регулярные выражения (RegEx) для сопоставления путей системных эндпоинтов роутера.
const (
	// DefaultMountPathPatternDebug матчит префикс профилировщика Go (/debug) и все вложенные пути (/debug/pprof/...).
	DefaultMountPathPatternDebug string = `^/debug(/.*)?$`

	// DefaultMountPathPatternSwagger матчит префикс документации Swagger UI (/swagger) и все его статические ресурсы.
	DefaultMountPathPatternSwagger string = `^/swagger(/.*)?$`

	// DefaultMountPathPatternStatus матчит префикс агрегатора проверок состояния (/status) и его подпути.
	DefaultMountPathPatternStatus string = `^/status(/.*)?$`

	// DefaultMountPathPatternMetrics матчит эндпоинт сбора Prometheus-метрик (/metrics).
	DefaultMountPathPatternMetrics string = `^/metrics(/.*)?$`

	// DefaultMountPathPatternStartupz матчит эндпоинт пробы завершения старта сервиса (/startupz).
	DefaultMountPathPatternStartupz string = `^/startupz/?$`

	// DefaultMountPathPatternLivez матчит эндпоинт пробы жизнеспособности процесса (/livez).
	DefaultMountPathPatternLivez string = `^/livez/?$`

	// DefaultMountPathPatternReadyz матчит эндпоинт пробы готовности сервиса к приёму трафика (/readyz).
	DefaultMountPathPatternReadyz string = `^/readyz/?$`
)

// MountPoint описывает монтируемый HTTP-обработчик, его префикс пути
// и опциональный список ролей RBAC (логика OR) для доступа к точке.
type MountPoint struct {
	Pattern string
	Handler http.Handler
	Roles   []string
}

// NewMountPoint создает экземпляр [MountPoint] для привязки HTTP-обработчика [http.Handler]
// к указанному шаблону маршрута pattern и опциональному набору требуемых ролей доступа.
func NewMountPoint(pattern string, handler http.Handler, roles ...string) *MountPoint {
	return &MountPoint{
		Pattern: pattern,
		Handler: handler,
		Roles:   roles,
	}
}

// BuildMountSwagger создаёт точку монтирования [MountPoint] с интерфейсом Swagger UI ([swagh.WrapHandler]).
// Если pattern пуст, используется [DefaultMountPathSwagger] ("/swagger").
func BuildMountSwagger(pattern string, roles ...string) *MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = DefaultMountPathSwagger
	}

	return NewMountPoint(pattern, swagh.WrapHandler, roles...)
}

// BuildMountStatus создаёт точку монтирования [MountPoint] для агрегатора проверок состояния ([health.Health]).
// Если pattern пуст, используется [DefaultMountPathStatus] ("/status").
// Если health равен nil, возвращает nil.
func BuildMountStatus(pattern string, health *health.Health, roles ...string) *MountPoint {
	if utils.IsNil(health) {
		return nil
	}
	if strings.TrimSpace(pattern) == "" {
		pattern = DefaultMountPathStatus
	}

	return NewMountPoint(pattern, health.Handler(), slices.Clone(roles)...)
}

// BuildMountMetrics создаёт точку монтирования [MountPoint] с обработчиком Prometheus-метрик ([promhttp.Handler]).
// Если pattern пуст, используется [DefaultMountPathMetrics] ("/metrics").
func BuildMountMetrics(pattern string, roles ...string) *MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = DefaultMountPathMetrics
	}

	return NewMountPoint(pattern, promhttp.Handler(), slices.Clone(roles)...)
}

// BuildMountLivez создаёт точку монтирования [MountPoint] для проверки жизнеспособности (Liveness Probe).
// Если pattern пуст, используется [DefaultMountPathLivez] ("/livez").
func BuildMountLivez(pattern string, livez LivezFunc, roles ...string) *MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = DefaultMountPathLivez
	}

	return NewMountPoint(pattern, LivezHandler(livez), slices.Clone(roles)...)
}

// BuildMountReadyz создаёт точку монтирования [MountPoint] для проверки готовности к трафику (Readiness Probe).
// Если pattern пуст, используется [DefaultMountPathReadyz] ("/readyz").
func BuildMountReadyz(pattern string, readyz ReadyzFunc, roles ...string) *MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = DefaultMountPathReadyz
	}

	return NewMountPoint(pattern, ReadyzHandler(readyz), slices.Clone(roles)...)
}

// BuildMountStartupz создаёт точку монтирования [MountPoint] для проверки завершения старта сервиса (Startup Probe).
// Если pattern пуст, используется [DefaultMountPathStartupz] ("/startupz").
func BuildMountStartupz(pattern string, startupz StartupzFunc, roles ...string) *MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = DefaultMountPathStartupz
	}

	return NewMountPoint(pattern, StartupzHandler(startupz), slices.Clone(roles)...)
}
