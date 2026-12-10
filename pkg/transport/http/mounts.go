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
	DefaultMountPathDebug    string = "/debug"
	DefaultMountPathSwagger  string = "/swagger"
	DefaultMountPathStatus   string = "/status"
	DefaultMountPathMetrics  string = "/metrics"
	DefaultMountPathStartupz string = "/startupz"
	DefaultMountPathLivez    string = "/livez"
	DefaultMountPathReadyz   string = "/readyz"
)

// MountPoint описывает монтируемый HTTP-обработчик, его префикс пути
// и опциональный список ролей RBAC (логика OR) для доступа к точке.
type MountPoint struct {
	Pattern string
	Handler http.Handler
	Roles   []string
}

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
