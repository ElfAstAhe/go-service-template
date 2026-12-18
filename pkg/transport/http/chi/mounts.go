package chi

import (
	"slices"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/go-chi/chi/v5/middleware"
)

// BuildMountDebug создаёт точку монтирования [http.MountPoint] с встроенным профилировщиком Go ([middleware.Profiler]).
//
// Если pattern не задан (пустая строка), используется путь по умолчанию [MountPathDebug] ("/debug").
// Необязательный список roles определяет роли RBAC (логика OR), которым разрешён доступ к профилировщику.
func BuildMountDebug(pattern string, roles ...string) *http.MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = http.DefaultMountPathDebug
	}

	return http.NewMountPoint(pattern, middleware.Profiler(), slices.Clone(roles)...)
}
