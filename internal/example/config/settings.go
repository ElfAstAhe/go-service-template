package config

import (
	pkgconf "github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/config/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/config/db"
	"github.com/ElfAstAhe/go-service-template/pkg/config/transport"
)

const (
	//nolint:gosec // G101 : это dev/test стенд
	defaultDBDSN                string = "postgres://test:password@localhost:5432/test?sslmode=disable&search_path=example_service"
	defaultTelemetryServiceName string = AppGroupName
	defaultConfigFile           string = "./example-service.yaml"
)

func buildSettings() pkgconf.Settings {
	return pkgconf.NewRootSettingsBuilder().
		WithSetting(pkgconf.KeyConfig, pkgconf.FlagConfig, defaultConfigFile, "application config file").
		WithSubBuilder(appSettingsBuilder("app", "app")).
		WithSubBuilder(auth.FullConfigSettingsBuilder("auth", "auth")).
		WithSubBuilder(transport.FullHTTPSettingsBuilder("http", "http")).
		WithSubBuilder(transport.FullGRPCSettingsBuilder("grpc", "grpc")).
		WithSubBuilder(logSettingsBuilder("log", "log")).
		WithSubBuilder(dbSettingsBuilder()).
		WithSubBuilder(telemetrySettingsBuilder()).
		Build()
}

func dbSettingsBuilder() *pkgconf.SettingsBuilder {
	return db.DefaultPgSettingsBuilder("db", "db").
		WithTemplated(db.TemplateKeyDSN, db.TemplateFlagDSN, defaultDBDSN, "%s DB connection string")
}

func telemetrySettingsBuilder() *pkgconf.SettingsBuilder {
	return pkgconf.DefaultTelemetrySettingsBuilder("telemetry", "telemetry").
		WithTemplated(pkgconf.TemplateKeyTelemetryServiceName, pkgconf.TemplateFlagTelemetryServiceName, defaultTelemetryServiceName, "%s app service name")
}
