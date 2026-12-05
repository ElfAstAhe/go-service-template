package metrics

import (
	"strings"
	"sync"

	"github.com/ElfAstAhe/go-service-template/pkg/db"
	"github.com/ElfAstAhe/go-service-template/pkg/db/postgres"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var (
	// dbStatsOnce гарантирует однократную регистрацию коллектора пула соединений в Prometheus
	// при повторных вызовах InitDBMetrics (например, в интеграционных тестах).
	dbStatsOnce sync.Once
)

// InitDBMetrics выполняет потокобезопасную регистрацию стандартного коллектора статистики пула
// соединений Go (sql.DBStats) в реестре Prometheus.
//
// Экспортирует стандартные метрики с лейблом db_name:
//   - go_sql_max_open_connections: лимит открытых соединений (SetMaxOpenConns)
//   - go_sql_open_connections: текущее количество открытых соединений (в работе и простаивающих)
//   - go_sql_in_use_connections: соединения, занятые выполнением запросов прямо сейчас
//   - go_sql_idle_connections: простаивающие соединения в пуле
//   - go_sql_wait_count_total: общее число ожиданий свободного соединения из пула
//   - go_sql_wait_duration_seconds_total: суммарное время ожидания свободного соединения
//   - go_sql_max_idle_closed_total / go_sql_max_idle_time_closed_total / go_sql_max_lifetime_closed_total
//
// Метод вызывается на этапе старта приложения внутри инфраструктурного контейнера (InfraContainer).
func InitDBMetrics(dbInst db.DB) {
	if dbInst == nil || dbInst.GetDB() == nil {
		return
	}

	dbStatsOnce.Do(func() {
		dbName := resolveDBName(dbInst)
		prometheus.MustRegister(collectors.NewDBStatsCollector(dbInst.GetDB(), dbName))
	})
}

func resolveDBName(dbInst db.DB) string {
	if pg, ok := dbInst.(*postgres.DB); ok && pg != nil {
		if appName := strings.TrimSpace(pg.Opts().ApplicationName); appName != "" {
			return appName
		}
		return "postgres"
	}

	return "default"
}
