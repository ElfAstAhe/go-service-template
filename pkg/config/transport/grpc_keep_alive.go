package transport

import (
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// CLI-флаги для настройки параметров жизненного цикла HTTP/2 соединений и серверных KeepAlive-проб.
const (
	TemplateFlagGRPCKeepAliveMaxConnIdle     string = "%s-keep-alive-max-conn-idle"      // CLI-флаг лимита простоя HTTP/2 соединений
	TemplateFlagGRPCKeepAliveMaxConnAge      string = "%s-keep-alive-max-conn-age"       // CLI-флаг лимита времени жизни коннекта (Ротация)
	TemplateFlagGRPCKeepAliveMaxConnAgeGrace string = "%s-keep-alive-max-conn-age-grace" // CLI-флаг Grace-периода мягкого закрытия старых gRPC запросов
	TemplateFlagGRPCKeepAliveTime            string = "%s-keep-alive-time"               // CLI-флаг интервала пинга KeepAlive со стороны сервера
	TemplateFlagGRPCKeepAliveTimeout         string = "%s-keep-alive-timeout"            // CLI-флаг таймаута ожидания ответа на KeepAlive пинг
)

// Строковые ключи Viper-маппинга для связывания серверных параметров KeepAlive gRPC-сервера.
const (
	TemplateKeyGRPCKeepAliveMaxConnIdle     string = "%s.max_conn_idle"
	TemplateKeyGRPCKeepAliveMaxConnAge      string = "%s.max_conn_age"
	TemplateKeyGRPCKeepAliveMaxConnAgeGrace string = "%s.max_conn_age_grace"
	TemplateKeyGRPCKeepAliveTime            string = "%s.time"
	TemplateKeyGRPCKeepAliveTimeout         string = "%s.timeout"
)

// Значения по умолчанию для серверных параметров KeepAlive и ротации HTTP/2 соединений.
const (
	// DefaultGRPCKeepAliveMaxConnIdle — даем соединениям «отдохнуть», но не убиваем их сразу, снижая нагрузку на сокеты.
	DefaultGRPCKeepAliveMaxConnIdle time.Duration = 5 * time.Minute

	// DefaultGRPCKeepAliveMaxConnAge — ротируем соединения раз в 20 минут для равномерной балансировки трафика внутри K8s.
	DefaultGRPCKeepAliveMaxConnAge time.Duration = 20 * time.Minute

	// DefaultGRPCKeepAliveMaxConnAgeGrace — Grace-период, чтобы активные gRPC-стримы успели довариться при ротации коннекта.
	DefaultGRPCKeepAliveMaxConnAgeGrace time.Duration = 1 * time.Minute

	DefaultGRPCKeepAliveTime    time.Duration = 2 * time.Minute  // Интервал превентивной отправки пингов для проверки живой TCP-сессии
	DefaultGRPCKeepAliveTimeout time.Duration = 20 * time.Second // Время ожидания ответа на пинг до принудительного дропа сокета
)

// GRPCKeepAliveConfig инкапсулирует параметры жизненного цикла HTTP/2 соединений и серверных KeepAlive-проб
// (соответствует [google.golang.org/grpc/keepalive.ServerParameters]).
type GRPCKeepAliveConfig struct {
	MaxConnIdle     time.Duration `mapstructure:"max_conn_idle" json:"max_conn_idle,omitempty" yaml:"max_conn_idle,omitempty" toml:"max_conn_idle,omitempty"`
	MaxConnAge      time.Duration `mapstructure:"max_conn_age" json:"max_conn_age,omitempty" yaml:"max_conn_age,omitempty" toml:"max_conn_age,omitempty"`
	MaxConnAgeGrace time.Duration `mapstructure:"max_conn_age_grace" json:"max_conn_age_grace,omitempty" yaml:"max_conn_age_grace,omitempty" toml:"max_conn_age_grace,omitempty"`
	Time            time.Duration `mapstructure:"time" json:"time,omitempty" yaml:"time,omitempty" toml:"time,omitempty"`
	Timeout         time.Duration `mapstructure:"timeout" json:"timeout,omitempty" yaml:"timeout,omitempty" toml:"timeout,omitempty"`
}

// NewGRPCKeepAliveConfig создает экземпляр [GRPCKeepAliveConfig] с заданными параметрами KeepAlive и ротации соединений.
func NewGRPCKeepAliveConfig(
	maxConnIdle time.Duration,
	maxConnAge time.Duration,
	maxConnAgeGrace time.Duration,
	time time.Duration,
	timeout time.Duration,
) *GRPCKeepAliveConfig {
	return &GRPCKeepAliveConfig{
		MaxConnIdle:     maxConnIdle,
		MaxConnAge:      maxConnAge,
		MaxConnAgeGrace: maxConnAgeGrace,
		Time:            time,
		Timeout:         timeout,
	}
}

// NewDefaultGRPCKeepAliveConfig создает экземпляр [GRPCKeepAliveConfig] со значениями по умолчанию.
func NewDefaultGRPCKeepAliveConfig() *GRPCKeepAliveConfig {
	return NewGRPCKeepAliveConfig(
		DefaultGRPCKeepAliveMaxConnIdle,
		DefaultGRPCKeepAliveMaxConnAge,
		DefaultGRPCKeepAliveMaxConnAgeGrace,
		DefaultGRPCKeepAliveTime,
		DefaultGRPCKeepAliveTimeout,
	)
}

// Validate проверяет корректность временных интервалов KeepAlive и ротации соединений на этапе инициализации конфигурации.
// Возвращает ошибку валидации при отрицательных значениях таймаутов.
func (kas *GRPCKeepAliveConfig) Validate() error {
	if kas.MaxConnIdle < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "max_conn_idle", "must be greater or equal zero", nil)
	}
	if kas.MaxConnAge < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "max_conn_age", "must be greater or equal zero", nil)
	}
	if kas.MaxConnAgeGrace < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "max_conn_age_grace", "must be greater or equal zero", nil)
	}
	if kas.Time < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "time", "must be greater or equal zero", nil)
	}
	if kas.Timeout < 0 {
		return errs.NewConfigValidateError("gRPC keep alive", "timeout", "must be greater or equal zero", nil)
	}

	return nil
}

// DefaultGRPCKeepAliveSettingsBuilder возвращает [config.SettingsBuilder] с базовыми серверными настройками KeepAlive для gRPC.
func DefaultGRPCKeepAliveSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyGRPCKeepAliveMaxConnIdle, TemplateFlagGRPCKeepAliveMaxConnIdle, DefaultGRPCKeepAliveMaxConnIdle, "%s gRPC keep alive max connection idle time").
		WithTemplated(TemplateKeyGRPCKeepAliveMaxConnAge, TemplateFlagGRPCKeepAliveMaxConnAge, DefaultGRPCKeepAliveMaxConnAge, "%s gRPC keep alive max connection age timeout").
		WithTemplated(TemplateKeyGRPCKeepAliveMaxConnAgeGrace, TemplateFlagGRPCKeepAliveMaxConnAgeGrace, DefaultGRPCKeepAliveMaxConnAgeGrace, "%s gRPC keep alive max connection age grace timeout").
		WithTemplated(TemplateKeyGRPCKeepAliveTime, TemplateFlagGRPCKeepAliveTime, DefaultGRPCKeepAliveTime, "%s gRPC keep alive time").
		WithTemplated(TemplateKeyGRPCKeepAliveTimeout, TemplateFlagGRPCKeepAliveTimeout, DefaultGRPCKeepAliveTimeout, "%s gRPC keep alive timeout")
}

// FullGRPCKeepAliveSettingsBuilder возвращает [config.SettingsBuilder] с полным набором серверных настроек KeepAlive для gRPC.
func FullGRPCKeepAliveSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultGRPCKeepAliveSettingsBuilder(keyPrefix, flagPrefix)
}
