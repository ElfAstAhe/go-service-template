package broker

import (
	"strings"
	"time"

	"github.com/ElfAstAhe/go-service-template/pkg/config"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
)

// flags templates
const (
	// TemplateFlagAMQPReceiverTargetName имя очереди брокера, которую слушает текущий воркер
	TemplateFlagAMQPReceiverTargetName string = "%s-arec-target-name"
	// TemplateFlagAMQPReceiverConnectTimeout лимит времени на установку логического канала
	TemplateFlagAMQPReceiverConnectTimeout string = "%s-arec-connect-timeout"
	// TemplateFlagAMQPReceiverShutdownTimeout лимит времени на мягкую остановку и коммит offset-ов
	TemplateFlagAMQPReceiverShutdownTimeout string = "%s-arec-shutdown-timeout"
	// TemplateFlagAMQPReceiverPrefetchCredit лимит QoS Prefetch: сколько сообщений воркер может удерживать в памяти без Ack
	//nolint:gosec // G101 : это флаги (параметры)
	TemplateFlagAMQPReceiverPrefetchCredit string = "%s-arec-prefetch-credit"
)

// keys templates
const (
	// TemplateKeyAMQPReceiverTargetName имя очереди брокера, которую слушает текущий воркер
	TemplateKeyAMQPReceiverTargetName string = "%s.target_name"
	// TemplateKeyAMQPReceiverConnectTimeout лимит времени на установку логического канала
	TemplateKeyAMQPReceiverConnectTimeout string = "%s.connect_timeout"
	// TemplateKeyAMQPReceiverShutdownTimeout лимит времени на мягкую остановку и коммит offset-ов
	TemplateKeyAMQPReceiverShutdownTimeout string = "%s.shutdown_timeout"
	// TemplateKeyAMQPReceiverPrefetchCredit лимит QoS Prefetch: сколько сообщений воркер может удерживать в памяти без Ack
	//nolint:gosec // G101 : это флаги (параметры)
	TemplateKeyAMQPReceiverPrefetchCredit string = "%s.prefetch_credit"
)

// ====================================================================
// amqp receiver
// ====================================================================
const (
	// DefaultAMQPReceiverConnectTimeout AMQP receiver лимит времени на установку логического канала
	DefaultAMQPReceiverConnectTimeout time.Duration = 10 * time.Second
	// DefaultAMQPReceiverShutdownTimeout AMQP receiver лимит времени на мягкую остановку и коммит offset-ов
	DefaultAMQPReceiverShutdownTimeout time.Duration = 15 * time.Second
	// DefaultAMQPReceiverPrefetchCredit лимит QoS Prefetch: сколько сообщений воркер может удерживать в памяти без Ack
	DefaultAMQPReceiverPrefetchCredit int = 100
)

// AMQPReceiverConfig инкапсулирует конфигурационные параметры получателя (Consumer / Receiver)
// для чтения сообщений из брокеров по протоколу AMQP 0-9-1.
//
// Управляет как сетевыми лимитами рантайма, так и стратегиями Backpressure для защиты
// оперативной памяти приложения от лавинообразных нагрузок.
type AMQPReceiverConfig struct {
	// TargetName имя очереди брокера, которую слушает текущий воркер.
	TargetName string `mapstructure:"target_name" json:"target_name,omitempty" yaml:"target_name,omitempty" toml:"target_name,omitempty"`

	// Сетевые таймауты получателя

	// ConnectTimeout лимит времени на установку логического канала (Default: 5s)
	ConnectTimeout time.Duration `mapstructure:"connect_timeout" json:"connect_timeout,omitempty" yaml:"connect_timeout,omitempty" toml:"connect_timeout,omitempty"`
	// ShutdownTimeout лимит времени на мягкую остановку и коммит offset-ов (Default: 5s)
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout" json:"shutdown_timeout,omitempty" yaml:"shutdown_timeout,omitempty" toml:"shutdown_timeout,omitempty"`

	// Параметры Backpressure для Receiver / Consumer

	// PrefetchCredit лимит QoS Prefetch: сколько сообщений воркер может удерживать в памяти без Ack (Default: 100)
	PrefetchCredit int `mapstructure:"prefetch_credit" json:"prefetch_credit,omitempty" yaml:"prefetch_credit,omitempty" toml:"prefetch_credit,omitempty"`
}

// NewAMQPReceiverConfig — фабричный конструктор конфигурации AMQP получателя.
func NewAMQPReceiverConfig(
	targetName string,
	connectTimeout time.Duration,
	shutdownTimeout time.Duration,
	prefetchCredit int,
) *AMQPReceiverConfig {
	return &AMQPReceiverConfig{
		TargetName:      targetName,
		ConnectTimeout:  connectTimeout,
		ShutdownTimeout: shutdownTimeout,
		PrefetchCredit:  prefetchCredit,
	}
}

// NewDefaultAMQPReceiverConfig собирает конфигурацию по умолчанию, наполняя её системными константными таймаутами.
func NewDefaultAMQPReceiverConfig() *AMQPReceiverConfig {
	return NewAMQPReceiverConfig(
		"", // Намеренно оставляем пустым, требуя явного переопределения в конфигурационных файлах
		DefaultAMQPReceiverConnectTimeout,
		DefaultAMQPReceiverShutdownTimeout,
		DefaultAMQPReceiverPrefetchCredit,
	)
}

// Validate осуществляет семантическую проверку параметров конфигурации на этапе запуска приложения (Bootstrap Phase).
// Полностью пресекает попытки запуска консьюмера брокера с отрицательным окном Backpressure или пустым именем очереди.
func (rc *AMQPReceiverConfig) Validate() error {
	if strings.TrimSpace(rc.TargetName) == "" {
		return errs.NewConfigValidateError("amqp receiver", "TargetName", "empty", nil)
	}
	if rc.ConnectTimeout <= 0 {
		return errs.NewConfigValidateError("amqp receiver", "ConnectTimeout", "less than 0", nil)
	}
	if rc.ShutdownTimeout <= 0 {
		return errs.NewConfigValidateError("amqp receiver", "ShutdownTimeout", "less than 0", nil)
	}
	if rc.PrefetchCredit <= 0 {
		return errs.NewConfigValidateError("amqp receiver", "PrefetchCredit", "less than 0", nil)
	}

	return nil
}

// DefaultAMQPReceiverSettingsBuilder AMQP Receiver settings with defaults SettingsBuilder
func DefaultAMQPReceiverSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return config.NewSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAMQPReceiverConnectTimeout, TemplateFlagAMQPReceiverConnectTimeout, DefaultAMQPReceiverConnectTimeout, "%s AMQP connect timeout").
		WithTemplated(TemplateKeyAMQPReceiverShutdownTimeout, TemplateFlagAMQPReceiverShutdownTimeout, DefaultAMQPReceiverShutdownTimeout, "%s AMQP shutdown timeout").
		WithTemplated(TemplateKeyAMQPReceiverPrefetchCredit, TemplateFlagAMQPReceiverPrefetchCredit, DefaultAMQPReceiverPrefetchCredit, "%s AMQP prefetch credit")
}

// FullAMQPReceiverSettingsBuilder AMQP Receiver all settings SettingsBuilder
func FullAMQPReceiverSettingsBuilder(keyPrefix, flagPrefix string) *config.SettingsBuilder {
	return DefaultAMQPReceiverSettingsBuilder(keyPrefix, flagPrefix).
		WithTemplated(TemplateKeyAMQPReceiverTargetName, TemplateFlagAMQPReceiverTargetName, "", "% AMQP receiver target name")
}
