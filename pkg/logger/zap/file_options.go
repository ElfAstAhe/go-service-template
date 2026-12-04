package zap

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
)

// Значения по умолчанию для конфигурации файлового стока логов и параметров ротации Lumberjack.
const (
	// DefaultFileOptionMaxSizeMb определяет максимальный размер одного файла логов в мегабайтах до его ротации.
	DefaultFileOptionMaxSizeMb int = 10
	// DefaultFileOptionMaxAgeDays определяет максимальное время хранения ротированных архивных файлов в днях.
	DefaultFileOptionMaxAgeDays int = 7
	// DefaultFileOptionMaxBackups определяет максимальное количество сохраняемых ротированных файлов (круговая перезапись).
	DefaultFileOptionMaxBackups int = 3
	// DefaultFileOptionBackupLocalTime определяет использование локального часового пояса в именах ротированных файлов (иначе UTC).
	DefaultFileOptionBackupLocalTime bool = true
	// DefaultFileOptionCompress определяет необходимость сжатия ротированных файлов логов в формат gzip.
	DefaultFileOptionCompress bool = true
	// DefaultFileOptionLevel задаёт минимальный уровень логирования для файлового стока по умолчанию.
	DefaultFileOptionLevel logger.Level = logger.LevelInfo
	// DefaultFileOptionEncoder задаёт формат сериализации записей в файл по умолчанию.
	DefaultFileOptionEncoder EncoderName = EncoderDefault
	// DefaultFileOptionEnv задаёт среду окржуения по умолчанию.
	DefaultFileOptionEnv Environment = EnvDevelopment
	// DefaultFileOptionTimeEncoder задаёт кодировщик даты и времени (по сути формта отображения даты и врмени) по умолчанию.
	DefaultFileOptionTimeEncoder TimeEncoderName = TimeEncoderNameISO8601
)

// FileOption представляет функциональную опцию (Functional Option) для настройки параметров FileOptions.
type FileOption func(*FileOptions)

// FileOptions инкапсулирует конфигурацию файлового стока логов и политику его круговой ротации.
type FileOptions struct {
	// Level задаёт минимальный порог важности сообщений, записываемых в данный файл.
	Level logger.Level
	// Env среда окружения (dev, test, prod)
	Env Environment
	// Encoder определяет формат представления записей в файле (FormatConsole или FormatJSON).
	Encoder EncoderName
	// TimeEncoder метод кодировки времени и даты (по сути отображаемый формат)
	TimeEncoder TimeEncoderName
	// FilePath задаёт полный или относительный путь к активному файлу логов.
	FilePath string
	// MaxSizeMb задаёт предельный размер файла в мегабайтах, при достижении которого выполняется ротация.
	MaxSizeMb int
	// MaxAgeDays задаёт срок хранения архивных файлов в днях до их автоматического удаления.
	MaxAgeDays int
	// MaxBackups ограничивает количество одновременно хранимых ротированных файлов (0 — без ограничения по количеству).
	MaxBackups int
	// BackupsLocalTime указывает, использовать ли локальное время сервера вместо UTC при формировании временной метки в имени архива.
	BackupsLocalTime bool
	// Compress включает автоматическое gzip-сжатие ротированных файлов логов.
	Compress bool
}

// NewFileOptions создаёт экземпляр FileOptions, инициализированный безопасными значениями по умолчанию.
func NewFileOptions() *FileOptions {
	return &FileOptions{
		Level:            DefaultFileOptionLevel,
		Env:              DefaultFileOptionEnv,
		Encoder:          DefaultFileOptionEncoder,
		TimeEncoder:      DefaultFileOptionTimeEncoder,
		MaxSizeMb:        DefaultFileOptionMaxSizeMb,
		MaxAgeDays:       DefaultFileOptionMaxAgeDays,
		MaxBackups:       DefaultFileOptionMaxBackups,
		BackupsLocalTime: DefaultFileOptionBackupLocalTime,
		Compress:         DefaultFileOptionCompress,
	}
}

// Validate проверяет корректность и семантическую непротиворечивость параметров файлового стока.
//
//goland:noinspection DuplicatedCode
func (fo *FileOptions) Validate() error {
	if err := fo.Level.Validate(); err != nil {
		return errs.NewCommonError("log level validation failed", err)
	}
	if err := fo.Env.Validate(); err != nil {
		return errs.NewCommonError("env validation failed", err)
	}
	if err := fo.Encoder.Validate(); err != nil {
		return errs.NewCommonError("encoder validation failed", err)
	}
	if err := fo.TimeEncoder.Validate(); err != nil {
		return errs.NewCommonError("time encoder validation failed", err)
	}
	if strings.TrimSpace(fo.FilePath) == "" {
		return errs.NewCommonError("file path is required", nil)
	}
	if fo.MaxSizeMb <= 0 {
		return errs.NewCommonError("max file size must be greater than 0", nil)
	}
	if fo.MaxAgeDays < 0 {
		return errs.NewCommonError("max file age must be greater or equal than 0", nil)
	}
	if fo.MaxBackups < 0 {
		return errs.NewCommonError("max file backup must be greater or equal 0", nil)
	}

	return nil
}

// =====================================================
// Fluent API
// =====================================================

// WithFileEnv устанавливает уровень среды (dev, prod, test)
func WithFileEnv(env Environment) FileOption {
	return func(fo *FileOptions) {
		fo.Env = env
	}
}

// WithFileTimeEncoder устанавливает кодировку даты и времени (по сути отображаемый формат даты)
func WithFileTimeEncoder(timeEncoder TimeEncoderName) FileOption {
	return func(fo *FileOptions) {
		fo.TimeEncoder = timeEncoder
	}
}

// WithFileLevel устанавливает минимальный уровень логирования для файлового стока.
func WithFileLevel(level logger.Level) FileOption {
	return func(fo *FileOptions) {
		fo.Level = level
	}
}

// WithFileEncoder устанавливает формат сериализации записей (json или console) для файлового стока.
func WithFileEncoder(encoder EncoderName) FileOption {
	return func(fo *FileOptions) {
		fo.Encoder = encoder
	}
}

// WithFilePath задаёт путь к целевому файлу логов.
func WithFilePath(path string) FileOption {
	return func(fo *FileOptions) {
		fo.FilePath = path
	}
}

// WithFileMaxSizeMb задаёт максимальный размер файла логов в мегабайтах до выполнения ротации.
func WithFileMaxSizeMb(size int) FileOption {
	return func(fo *FileOptions) {
		fo.MaxSizeMb = size
	}
}

// WithFileMaxAgeDays задаёт максимальный срок хранения ротированных файлов в днях.
func WithFileMaxAgeDays(age int) FileOption {
	return func(fo *FileOptions) {
		fo.MaxAgeDays = age
	}
}

// WithFileMaxBackups задаёт максимальное количество сохраняемых архивных копий при круговой ротации.
func WithFileMaxBackups(maxBackups int) FileOption {
	return func(fo *FileOptions) {
		fo.MaxBackups = maxBackups
	}
}

// WithFileBackupNameLocalTime определяет, использовать ли локальное время вместо UTC в именах архивных файлов.
func WithFileBackupNameLocalTime(usage bool) FileOption {
	return func(fo *FileOptions) {
		fo.BackupsLocalTime = usage
	}
}

// WithFileCompress включает или отключает gzip-сжатие ротированных файлов логов.
func WithFileCompress(compress bool) FileOption {
	return func(fo *FileOptions) {
		fo.Compress = compress
	}
}
