package transport

import (
	"os"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// CLI-флаги для настройки транспортных параметров и KeepAlive-политик gRPC-сервера.
const (
	TemplateFlagGRPCNetwork              string = "%s-network"                // CLI-флаг сетевого протокола (tcp, unix)
	TemplateFlagGRPCAddress              string = "%s-address"                // CLI-флаг сетевого адреса gRPC слушателя
	TemplateFlagGRPCMaxConnIdle          string = "%s-max-conn-idle"          // CLI-флаг лимита простоя HTTP/2 соединений
	TemplateFlagGRPCMaxConnAge           string = "%s-max-conn-age"           // CLI-флаг лимита времени жизни коннекта (Ротация)
	TemplateFlagGRPCMaxConnAgeGrace      string = "%s-max-conn-age-grace"     // CLI-флаг Grace-периода мягкого закрытия старых gRPC запросов
	TemplateFlagGRPCTimeout              string = "%s-timeout"                // CLI-флаг сетевого таймаута gRPC операций / handshake
	TemplateFlagGRPCMaxRecvMsgSize       string = "%s-max-recv-msg-size"      // CLI-флаг максимального размера входящего сообщения в байтах
	TemplateFlagGRPCMaxSendMsgSize       string = "%s-max-send-msg-size"      // CLI-флаг максимального размера исходящего сообщения в байтах
	TemplateFlagGRPCMaxConcurrentStreams string = "%s-max-concurrent-streams" // CLI-флаг лимита одновременных HTTP/2 стримов на соединение
	TemplateFlagGRPCSecure               string = "%s-secure"                 // CLI-флаг включения TLS на gRPC сервере
	TemplateFlagGRPCCertificatePath      string = "%s-certificate-path"       // CLI-флаг пути к файлу TLS сертификата сервера
	TemplateFlagGRPCPrivateKeyPath       string = "%s-private-key-path"       // CLI-флаг пути к файлу приватного ключа сервера
	TemplateFlagGRPCEnableReflection     string = "%s-enable-reflection"      // CLI-флаг регистрации gRPC Server Reflection
	TemplateFlagGRPCEnableHealthCheck    string = "%s-enable-health-check"    // CLI-флаг регистрации стандартного gRPC Health Check сервиса
	TemplateFlagGRPCShutdownTimeout      string = "%s-shutdown-timeout"       // CLI-флаг таймаута мягкого гашения gRPC сервера
)

// Строковые ключи Viper-маппинга для иерархического связывания параметров gRPC сервера.
const (
	TemplateKeyGRPCNetwork              string = "%s.network"
	TemplateKeyGRPCAddress              string = "%s.address"
	TemplateKeyGRPCMaxConnIdle          string = "%s.max_conn_idle"
	TemplateKeyGRPCMaxConnAge           string = "%s.max_conn_age"
	TemplateKeyGRPCMaxConnAgeGrace      string = "%s.max_conn_age_grace"
	TemplateKeyGRPCTimeout              string = "%s.timeout"
	TemplateKeyGRPCMaxRecvMsgSize       string = "%s.max_recv_msg_size"
	TemplateKeyGRPCMaxSendMsgSize       string = "%s.max_send_msg_size"
	TemplateKeyGRPCMaxConcurrentStreams string = "%s.max_concurrent_streams"
	TemplateKeyGRPCSecure               string = "%s.secure"
	TemplateKeyGRPCCertificatePath      string = "%s.certificate_path"
	TemplateKeyGRPCPrivateKeyPath       string = "%s.private_key_path"
	TemplateKeyGRPCEnableReflection     string = "%s.enable_reflection"
	TemplateKeyGRPCEnableHealthCheck    string = "%s.enable_health_check"
	TemplateKeyGRPCShutdownTimeout      string = "%s.shutdown_timeout"
)

// Настройки по умолчанию и политики балансировки HTTP/2 соединений для gRPC-транспорта.
const (
	DefaultGRPCNetwork string = "tcp"             // Сетевой протокол по умолчанию
	DefaultGRPCAddress string = "localhost:50051" // Сетевой интерфейс и порт по умолчанию для gRPC-слушателя

	// DefaultGRPCMaxConnIdle — даем соединениям «отдохнуть», но не убиваем их сразу, снижая нагрузку на сокеты.
	DefaultGRPCMaxConnIdle time.Duration = 5 * time.Minute

	// DefaultGRPCMaxConnAge — ротируем соединения раз в 20 минут для равномерной балансировки трафика внутри K8s.
	DefaultGRPCMaxConnAge time.Duration = 20 * time.Minute

	// DefaultGRPCMaxConnAgeGrace — Grace-период, чтобы активные gRPC-стримы успели довариться при ротации коннекта.
	DefaultGRPCMaxConnAgeGrace time.Duration = 1 * time.Minute

	DefaultGRPCTimeout              time.Duration = 5 * time.Second // Жесткий порог ожидания выполнения gRPC операции / handshake
	DefaultGRPCMaxRecvMsgSize       int           = 4 * 1024 * 1024 // 4 MiB — стандартный лимит входящего сообщения gRPC
	DefaultGRPCMaxSendMsgSize       int           = 4 * 1024 * 1024 // 4 MiB — симметричный лимит исходящего сообщения gRPC
	DefaultGRPCMaxConcurrentStreams int           = 0               // 0 — использовать дефолт gRPC (без явного ограничения)
	DefaultGRPCSecure               bool          = false           // По умолчанию TLS отключен (терминируется на Ingress/Mesh или включается явно)
	DefaultGRPCCertificatePath      string        = ""
	DefaultGRPCPrivateKeyPath       string        = ""
	DefaultGRPCEnableReflection     bool          = false // В продакшене по умолчанию выключено из соображений безопасности
	DefaultGRPCEnableHealthCheck    bool          = true  // Стандартный gRPC Health Checking включен по умолчанию для K8s/LB проб
	DefaultGRPCShutdownTimeout      time.Duration = 15 * time.Second
)

// GRPCConfig — настройки gRPC сервера.
//
// Инкапсулирует конфигурационные параметры gRPC-транспорта, включая сетевую адресацию,
// лимиты сообщений и потоков, TLS-безопасность, системные сервисы и KeepAlive-политики.
type GRPCConfig struct {
	Network              string               `mapstructure:"network" json:"network,omitempty" yaml:"network,omitempty" toml:"network,omitempty"`
	Address              string               `mapstructure:"address" json:"address,omitempty" yaml:"address,omitempty" toml:"address,omitempty"`
	MaxConnIdle          time.Duration        `mapstructure:"max_conn_idle" json:"max_conn_idle,omitempty" yaml:"max_conn_idle,omitempty" toml:"max_conn_idle,omitempty"`
	MaxConnAge           time.Duration        `mapstructure:"max_conn_age" json:"max_conn_age,omitempty" yaml:"max_conn_age,omitempty" toml:"max_conn_age,omitempty"`
	MaxConnAgeGrace      time.Duration        `mapstructure:"max_conn_age_grace" json:"max_conn_age_grace,omitempty" yaml:"max_conn_age_grace,omitempty" toml:"max_conn_age_grace,omitempty"`
	Timeout              time.Duration        `mapstructure:"timeout" json:"timeout,omitempty" yaml:"timeout,omitempty" toml:"timeout,omitempty"`
	KeepAlive            *GRPCKeepAliveConfig `mapstructure:"keep_alive" json:"keep_alive,omitempty" yaml:"keep_alive,omitempty" toml:"keep_alive,omitempty"`
	MaxRecvMsgSize       int                  `mapstructure:"max_recv_msg_size" json:"max_recv_msg_size,omitempty" yaml:"max_recv_msg_size,omitempty" toml:"max_recv_msg_size,omitempty"`
	MaxSendMsgSize       int                  `mapstructure:"max_send_msg_size" json:"max_send_msg_size,omitempty" yaml:"max_send_msg_size,omitempty" toml:"max_send_msg_size,omitempty"`
	MaxConcurrentStreams int                  `mapstructure:"max_concurrent_streams" json:"max_concurrent_streams,omitempty" yaml:"max_concurrent_streams,omitempty" toml:"max_concurrent_streams,omitempty"`
	Secure               bool                 `mapstructure:"secure" json:"secure,omitempty" yaml:"secure,omitempty" toml:"secure,omitempty"`
	CertificatePath      string               `mapstructure:"certificate_path" json:"certificate_path,omitempty" yaml:"certificate_path,omitempty" toml:"certificate_path,omitempty"`
	PrivateKeyPath       string               `mapstructure:"private_key_path" json:"private_key_path,omitempty" yaml:"private_key_path,omitempty" toml:"private_key_path,omitempty"`
	EnableReflection     bool                 `mapstructure:"enable_reflection" json:"enable_reflection,omitempty" yaml:"enable_reflection,omitempty" toml:"enable_reflection,omitempty"`
	EnableHealthCheck    bool                 `mapstructure:"enable_health_check" json:"enable_health_check,omitempty" yaml:"enable_health_check,omitempty" toml:"enable_health_check,omitempty"`
	ShutdownTimeout      time.Duration        `mapstructure:"shutdown_timeout" json:"shutdown_timeout,omitempty" yaml:"shutdown_timeout,omitempty" toml:"shutdown_timeout,omitempty"`
}

// NewGRPCConfig создает экземпляр [GRPCConfig] с базовыми сетевыми и KeepAlive-параметрами.
func NewGRPCConfig(
	network string,
	address string,
	maxConnIdle time.Duration,
	maxConnAge time.Duration,
	maxConnAgeGrace time.Duration,
	timeout time.Duration,
	keepAlive *GRPCKeepAliveConfig,
	maxRecvMsgSize int,
	maxSendMsgSize int,
	maxConcurrentStreams int,
	secure bool,
	certificatePath string,
	privateKeyPath string,
	enableReflection bool,
	enableHealthCheck bool,
	shutdownTimeout time.Duration,
) *GRPCConfig {
	return &GRPCConfig{
		Network:              network,
		Address:              address,
		MaxConnIdle:          maxConnIdle,
		MaxConnAge:           maxConnAge,
		MaxConnAgeGrace:      maxConnAgeGrace,
		Timeout:              timeout,
		KeepAlive:            keepAlive,
		MaxRecvMsgSize:       maxRecvMsgSize,
		MaxSendMsgSize:       maxSendMsgSize,
		MaxConcurrentStreams: maxConcurrentStreams,
		Secure:               secure,
		CertificatePath:      certificatePath,
		PrivateKeyPath:       privateKeyPath,
		EnableReflection:     enableReflection,
		EnableHealthCheck:    enableHealthCheck,
		ShutdownTimeout:      shutdownTimeout,
	}
}

// NewDefaultGRPCConfig создает экземпляр [GRPCConfig] со значениями по умолчанию.
func NewDefaultGRPCConfig() *GRPCConfig {
	return NewGRPCConfig(
		DefaultGRPCNetwork,
		DefaultGRPCAddress,
		DefaultGRPCMaxConnIdle,
		DefaultGRPCMaxConnAge,
		DefaultGRPCMaxConnAgeGrace,
		DefaultGRPCTimeout,
		NewDefaultGRPCKeepAliveConfig(),
		DefaultGRPCMaxRecvMsgSize,
		DefaultGRPCMaxSendMsgSize,
		DefaultGRPCMaxConcurrentStreams,
		DefaultGRPCSecure,
		DefaultGRPCCertificatePath,
		DefaultGRPCPrivateKeyPath,
		DefaultGRPCEnableReflection,
		DefaultGRPCEnableHealthCheck,
		DefaultGRPCShutdownTimeout,
	)
}

// Validate осуществляет семантическую проверку параметров gRPC-транспорта на этапе запуска приложения (Bootstrap Phase).
func (gc *GRPCConfig) Validate() error {
	if gc.Network == "" {
		return errs.NewConfigValidateError("gRPC", "network", "must not be empty", nil)
	}
	if gc.Address == "" {
		return errs.NewConfigValidateError("gRPC", "address", "must not be empty", nil)
	}
	if gc.MaxConnIdle < 0 {
		return errs.NewConfigValidateError("gRPC", "max_conn_idle", "must be greater or equal zero", nil)
	}
	if gc.MaxConnAge < 0 {
		return errs.NewConfigValidateError("gRPC", "max_conn_age", "must be greater or equal zero", nil)
	}
	if gc.MaxConnAgeGrace < 0 {
		return errs.NewConfigValidateError("gRPC", "max_conn_age_grace", "must be greater or equal zero", nil)
	}
	if gc.Timeout < 0 {
		return errs.NewConfigValidateError("gRPC", "timeout", "must be greater or equal zero", nil)
	}
	if !utils.IsNil(gc.KeepAlive) {
		if err := gc.KeepAlive.Validate(); err != nil {
			return errs.NewConfigValidateError("gRPC", "keep_alive", "validation failed", err)
		}
	}
	if gc.MaxRecvMsgSize < 0 {
		return errs.NewConfigValidateError("gRPC", "max_recv_msg_size", "must be greater or equal zero", nil)
	}
	if gc.MaxSendMsgSize < 0 {
		return errs.NewConfigValidateError("gRPC", "max_send_msg_size", "must be greater or equal zero", nil)
	}
	if gc.MaxConcurrentStreams < 0 {
		return errs.NewConfigValidateError("gRPC", "max_concurrent_streams", "must be greater or equal zero", nil)
	}
	if gc.Secure {
		if gc.CertificatePath == "" {
			return errs.NewConfigValidateError("gRPC", "certificate_path", "must not be empty when secure is enabled", nil)
		}
		if gc.PrivateKeyPath == "" {
			return errs.NewConfigValidateError("gRPC", "private_key_path", "must not be empty when secure is enabled", nil)
		}
		// Проактивно проверяем доступность и целостность ключевой пары в файловой системе (Fail-Fast паттерн)
		if _, err := os.Stat(gc.PrivateKeyPath); err != nil {
			return errs.NewConfigValidateError("gRPC", "private_key_path", "must be a valid path", err)
		}
		if _, err := os.Stat(gc.CertificatePath); err != nil {
			return errs.NewConfigValidateError("gRPC", "certificate_path", "must be a valid path", err)
		}
	}
	if gc.ShutdownTimeout < 0 {
		return errs.NewConfigValidateError("gRPC", "shutdown_timeout", "must be greater or equal zero", nil)
	}
	return nil
}

// DefaultGRPCSettingsBuilder возвращает [config.SettingsBuilder] с базовыми настройками gRPC сервера.
func DefaultGRPCSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyGRPCNetwork, TemplateFlagGRPCNetwork, DefaultGRPCNetwork, "%s gRPC network protocol").
		WithTemplated(TemplateKeyGRPCAddress, TemplateFlagGRPCAddress, DefaultGRPCAddress, "%s gRPC address").
		WithTemplated(TemplateKeyGRPCMaxConnIdle, TemplateFlagGRPCMaxConnIdle, DefaultGRPCMaxConnIdle, "%s gRPC max connection idle time").
		WithTemplated(TemplateKeyGRPCMaxConnAge, TemplateFlagGRPCMaxConnAge, DefaultGRPCMaxConnAge, "%s gRPC max connection age timeout").
		WithTemplated(TemplateKeyGRPCMaxConnAgeGrace, TemplateFlagGRPCMaxConnAgeGrace, DefaultGRPCMaxConnAgeGrace, "%s gRPC max connection age grace timeout").
		WithTemplated(TemplateKeyGRPCTimeout, TemplateFlagGRPCTimeout, DefaultGRPCTimeout, "%s gRPC timeout").
		WithSubBuilder(DefaultGRPCKeepAliveSettingsBuilder("keep_alive", "")).
		WithTemplated(TemplateKeyGRPCMaxRecvMsgSize, TemplateFlagGRPCMaxRecvMsgSize, DefaultGRPCMaxRecvMsgSize, "%s gRPC max receive message size in bytes").
		WithTemplated(TemplateKeyGRPCMaxSendMsgSize, TemplateFlagGRPCMaxSendMsgSize, DefaultGRPCMaxSendMsgSize, "%s gRPC max send message size in bytes").
		WithTemplated(TemplateKeyGRPCMaxConcurrentStreams, TemplateFlagGRPCMaxConcurrentStreams, DefaultGRPCMaxConcurrentStreams, "%s gRPC max concurrent streams").
		WithTemplated(TemplateKeyGRPCSecure, TemplateFlagGRPCSecure, DefaultGRPCSecure, "%s gRPC enable TLS").
		WithTemplated(TemplateKeyGRPCCertificatePath, TemplateFlagGRPCCertificatePath, DefaultGRPCCertificatePath, "%s gRPC TLS certificate file path").
		WithTemplated(TemplateKeyGRPCPrivateKeyPath, TemplateFlagGRPCPrivateKeyPath, DefaultGRPCPrivateKeyPath, "%s gRPC TLS private key file path").
		WithTemplated(TemplateKeyGRPCEnableReflection, TemplateFlagGRPCEnableReflection, DefaultGRPCEnableReflection, "%s gRPC enable server reflection").
		WithTemplated(TemplateKeyGRPCEnableHealthCheck, TemplateFlagGRPCEnableHealthCheck, DefaultGRPCEnableHealthCheck, "%s gRPC enable health check service").
		WithTemplated(TemplateKeyGRPCShutdownTimeout, TemplateFlagGRPCShutdownTimeout, DefaultGRPCShutdownTimeout, "%s gRPC shutdown timeout")
}

// FullGRPCSettingsBuilder возвращает [config.SettingsBuilder] со всеми расширенными настройками gRPC сервера.
func FullGRPCSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultGRPCSettingsBuilder(keyPrefix, flagPrefix)
}
