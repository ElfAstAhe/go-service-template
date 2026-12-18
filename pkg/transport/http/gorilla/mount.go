package gorilla

import (
	"slices"
	"strings"

	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
)

// BuildMountDebug создаёт точку монтирования [pkghttp.MountPoint] со стандартным профилировщиком Go ([DebugHandler]).
//
// Если pattern не задан (пустая строка), используется путь по умолчанию [pkghttp.DefaultMountPathDebug] ("/debug").
// Необязательный список roles определяет роли RBAC (логика OR), которым разрешён доступ к профилировщику.
func BuildMountDebug(pattern string, roles ...string) *pkghttp.MountPoint {
	if strings.TrimSpace(pattern) == "" {
		pattern = pkghttp.DefaultMountPathDebug
	}

	return pkghttp.NewMountPoint(pattern, DebugHandler(), slices.Clone(roles)...)
}
