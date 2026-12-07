package config

import (
	"errors"
	"strings"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	// AppGroupName определяет константное системное имя группы горизонтально масштабированных микросервисов
	AppGroupName string = "example-service"
	// ApplicationName определяет константное системное имя текущего микросервиса, реальное наименование будет в Config.App.NodeName
	ApplicationName string = "example-service"
)

// Config — корневой объект
type Config struct {
	App       *AppConfig               `mapstructure:"app" json:"app,omitempty" yaml:"app,omitempty" toml:"app,omitempty"`
	HTTP      *pkgconf.HTTPConfig      `mapstructure:"http" json:"http,omitempty" yaml:"http,omitempty" toml:"http,omitempty"`
	GRPC      *pkgconf.GRPCConfig      `mapstructure:"grpc" json:"grpc,omitempty" yaml:"grpc,omitempty" toml:"grpc,omitempty"`
	Log       *LogConfig               `mapstructure:"log" json:"log,omitempty" yaml:"log,omitempty" toml:"log,omitempty"`
	DB        *pkgconf.PgDBConfig      `mapstructure:"db" json:"db,omitempty" yaml:"db,omitempty" toml:"db,omitempty"`
	Telemetry *pkgconf.TelemetryConfig `mapstructure:"telemetry" json:"telemetry,omitempty" yaml:"telemetry,omitempty" toml:"telemetry,omitempty"`
}

var _ pkgconf.Validator = (*Config)(nil)

// linker params
var (
	AppName      string
	AppVersion   string
	AppBuildTime string
)

func NewConfig(
	app *AppConfig,
	HTTP *pkgconf.HTTPConfig,
	GRPC *pkgconf.GRPCConfig,
	log *LogConfig,
	db *pkgconf.PgDBConfig,
	telemetry *pkgconf.TelemetryConfig,
) *Config {
	return &Config{
		App:       app,
		HTTP:      HTTP,
		GRPC:      GRPC,
		Log:       log,
		DB:        db,
		Telemetry: telemetry,
	}
}

func NewDefaultConfig() *Config {
	defTelemetryConf := pkgconf.NewDefaultTelemetryConfig()
	defTelemetryConf.ServiceName = defaultTelemetryServiceName
	defDBConf := pkgconf.NewDefaultPgDBConfig()
	defDBConf.DSN = defaultDBDSN

	return NewConfig(
		NewDefaultAppConfig(),
		pkgconf.NewDefaultHTTPConfig(),
		pkgconf.NewDefaultGRPCConfig(),
		NewDefaultLogConfig(),
		defDBConf,
		defTelemetryConf,
	)
}

func (c *Config) Validate() error {
	validators := []pkgconf.Validator{
		c.App,
		//		c.Auth,
		c.HTTP,
		c.GRPC,
		c.Log,
		c.DB,
		c.Telemetry,
	}

	var validateErrs []error
	for _, validator := range validators {
		validateErrs = append(validateErrs, validator.Validate())
	}
	err := errors.Join(validateErrs...)
	if err != nil {
		return errs.NewConfigValidateError("config", "config", "all config validation failed", err)
	}

	return nil
}

// Load собирает конфигурацию из: Flags -> ENV -> YAML -> Defaults
func Load() (*Config, error) {
	// 0. logger
	log := logger.GetLogger("config")

	// 1. Instances.
	settings := buildSettings()
	v := viper.New()
	fs := pflag.NewFlagSet("app-cmd-flags", pflag.PanicOnError)

	// 2. Init flags.
	if err := settings.InitFlags(fs); err != nil {
		return nil, errs.NewConfigError("flags initialization failed", err)
	}

	// 3. Init keys.
	if err := settings.InitKeys(v); err != nil {
		return nil, errs.NewConfigError("keys initialization failed", err)
	}

	// 4. Binds.
	if err := settings.BindKeysAndFlags(v, fs); err != nil {
		return nil, errs.NewConfigError("keys and flags binding failed", err)
	}

	// 5. Настройка Переменных окружения (ENV). Используем механизм AutomaticEnv
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	// 6. Чтение файла конфигурации
	confPath := v.GetString(pkgconf.KeyConfig)
	v.SetConfigFile(confPath)

	if err := v.ReadInConfig(); err != nil {
		// Если файла нет — это предупреждение, но не фатальная ошибка (могут быть ENV)
		log.Warnf("config file not found [%s]\n", confPath)
	}

	// 7. Маппинг в структуру
	var res = NewDefaultConfig()
	if err := v.Unmarshal(res); err != nil {
		return nil, errs.NewConfigError("failed to unmarshal config struct", err)
	}

	// 8. Итоговая валидация по всем слоям
	if err := res.Validate(); err != nil {
		return nil, errs.NewConfigError("config validation failed", err)
	}

	return res, nil
}
