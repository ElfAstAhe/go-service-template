package config

import (
	"errors"

	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/config/auth"
	pkgcfgdb "github.com/ElfAstAhe/go-service-template/pkg/config/db"
	pkgcfgtrn "github.com/ElfAstAhe/go-service-template/pkg/config/transport"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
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
	Auth      *auth.Config             `mapstructure:"auth" json:"auth,omitempty" yaml:"auth,omitempty" toml:"auth,omitempty"`
	HTTP      *pkgcfgtrn.HTTPConfig    `mapstructure:"http" json:"http,omitempty" yaml:"http,omitempty" toml:"http,omitempty"`
	GRPC      *pkgcfgtrn.GRPCConfig    `mapstructure:"grpc" json:"grpc,omitempty" yaml:"grpc,omitempty" toml:"grpc,omitempty"`
	Log       *LogConfig               `mapstructure:"log" json:"log,omitempty" yaml:"log,omitempty" toml:"log,omitempty"`
	DB        *pkgcfgdb.PgConfig       `mapstructure:"db" json:"db,omitempty" yaml:"db,omitempty" toml:"db,omitempty"`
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
	auth *auth.Config,
	HTTP *pkgcfgtrn.HTTPConfig,
	GRPC *pkgcfgtrn.GRPCConfig,
	log *LogConfig,
	db *pkgcfgdb.PgConfig,
	telemetry *pkgconf.TelemetryConfig,
) *Config {
	return &Config{
		App:       app,
		Auth:      auth,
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
	defDBConf := pkgcfgdb.NewDefaultPgConfig()
	defDBConf.DSN = defaultDBDSN

	return NewConfig(
		NewDefaultAppConfig(),
		auth.NewDefaultConfig(),
		pkgcfgtrn.NewDefaultHTTPConfig(),
		pkgcfgtrn.NewDefaultGRPCConfig(),
		NewDefaultLogConfig(),
		defDBConf,
		defTelemetryConf,
	)
}

func (c *Config) Validate() error {
	if utils.IsNil(c) {
		return errs.NewConfigValidateError("config", "config", "config is nil", nil)
	}

	validators := []struct {
		name string
		val  pkgconf.Validator
	}{
		{"app", c.App},
		{"auth", c.Auth},
		{"http", c.HTTP},
		{"grpc", c.GRPC},
		{"log", c.Log},
		{"db", c.DB},
		{"telemetry", c.Telemetry},
	}

	var validateErrs []error
	for _, item := range validators {
		if utils.IsNil(item.val) {
			validateErrs = append(validateErrs, errs.NewConfigValidateError("config", item.name, "is required", nil))
			continue
		}
		validateErrs = append(validateErrs, item.val.Validate())
	}
	if err := errors.Join(validateErrs...); err != nil {
		return errs.NewConfigValidateError("config", "config", "all config validation failed", err)
	}

	return nil
}

// Load собирает конфигурацию из: Flags -> ENV -> YAML -> Defaults
func Load() (*Config, error) {
	return pkgconf.Load(buildSettings, NewDefaultConfig)
}
