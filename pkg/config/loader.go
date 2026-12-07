package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// SettingsBuilderFunc определяет сигнатуру функции построения реестра настроек [Settings] микросервиса.
type SettingsBuilderFunc func() Settings

// DefaultConfigFactoryFunc определяет сигнатуру фабрики создания пустой/дефолтной конфигурации [C].
type DefaultConfigFactoryFunc[C Validator] func() C

// Load выполняет унифицированный конвейер загрузки конфигурации микросервиса
// с соблюдением каноничной иерархии приоритетов: CLI Flags -> ENV -> Config File -> Defaults.
func Load[C Validator](
	buildSettings SettingsBuilderFunc,
	defaultFactory DefaultConfigFactoryFunc[C],
) (C, error) {
	var nilInstance C
	if utils.IsNil(buildSettings) {
		return nilInstance, errs.NewInvalidArgumentError("buildSettings", "is required")
	}
	if utils.IsNil(defaultFactory) {
		return nilInstance, errs.NewInvalidArgumentError("defaultFactory", "is required")
	}

	log := logger.GetLogger("config")

	// 1. Instances
	settings := buildSettings()
	if utils.IsNil(settings) {
		return nilInstance, errs.NewConfigError("buildSettings returned nil", nil)
	}
	v := viper.New()
	fs := pflag.NewFlagSet("app-cmd-flags", pflag.PanicOnError)

	// 2. Init flags
	if err := settings.InitFlags(fs); err != nil {
		return nilInstance, errs.NewConfigError("flags initialization failed", err)
	}

	// 3. Init keys
	if err := settings.InitKeys(v); err != nil {
		return nilInstance, errs.NewConfigError("keys initialization failed", err)
	}

	// 4. Binds
	if err := settings.BindKeysAndFlags(v, fs); err != nil {
		return nilInstance, errs.NewConfigError("keys and flags binding failed", err)
	}

	// 5. Настройка переменных окружения (ENV)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	// 6. Чтение файла конфигурации
	confPath := strings.TrimSpace(v.GetString(KeyConfig))
	if confPath != "" {
		v.SetConfigFile(confPath)
		if err := v.ReadInConfig(); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				log.Warnf("config file not found [%s]", confPath)
			} else {
				return nilInstance, errs.NewConfigError(fmt.Sprintf("failed to read config file [%s]", confPath), err)
			}
		}
	}

	// 7. Маппинг в структуру
	res := defaultFactory()
	if utils.IsNil(res) {
		return nilInstance, errs.NewConfigError("defaultFactory returned nil", nil)
	}
	if err := v.Unmarshal(res); err != nil {
		return nilInstance, errs.NewConfigError("failed to unmarshal config struct", err)
	}

	// 8. Итоговая валидация по всем слоям
	if err := res.Validate(); err != nil {
		return nilInstance, errs.NewConfigError("config validation failed", err)
	}

	return res, nil
}
