package domain

// Прикладные константы ролей (RBAC) для сервиса-примера (example-service).
const (
	// RoleUser определяет базовую роль аутентифицированного пользователя сервиса-примера.
	RoleUser string = "example-user"

	// RoleAdmin определяет роль администратора с полным доступом к ресурсам и системным точкам сервиса-примера.
	RoleAdmin string = "example-admin"

	// RoleOps определяет эксплуатационную роль для инженеров сопровождения (доступ к pprof, status, диагностике).
	RoleOps string = "example-ops"

	// RoleMonitoring определяет сервисную роль для систем телеметрии и сбора метрик (Prometheus).
	RoleMonitoring string = "example-monitoring"

	// RoleDeveloper определяет роль разработчика с доступом к документации API (Swagger) и отладочным инструментам.
	RoleDeveloper string = "example-developer"
)
