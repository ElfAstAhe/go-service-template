package v2

import (
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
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
	// DefaultFileOptionFormat задаёт формат сериализации записей в файл по умолчанию.
	DefaultFileOptionFormat Format = FormatConsole
	// DefaultFileOptionLevel задаёт минимальный уровень логирования для файлового стока по умолчанию.
	DefaultFileOptionLevel Level = LevelInfo
)

// FileOption представляет функциональную опцию (Functional Option) для настройки параметров FileOptions.
type FileOption func(*FileOptions)

// FileOptions инкапсулирует конфигурацию файлового стока логов и политику его круговой ротации.
type FileOptions struct {
	// Level задаёт минимальный порог важности сообщений, записываемых в данный файл.
	Level Level
	// Format определяет формат представления записей в файле (FormatConsole или FormatJSON).
	Format Format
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
	// factoryBuilder
	factoryBuilder func() SinkFactory
}

// NewFileOptions создаёт экземпляр FileOptions, инициализированный безопасными значениями по умолчанию.
func NewFileOptions() *FileOptions {
	return &FileOptions{
		Level:            DefaultFileOptionLevel,
		Format:           DefaultFileOptionFormat,
		MaxSizeMb:        DefaultFileOptionMaxSizeMb,
		MaxAgeDays:       DefaultFileOptionMaxAgeDays,
		MaxBackups:       DefaultFileOptionMaxBackups,
		BackupsLocalTime: DefaultFileOptionBackupLocalTime,
		Compress:         DefaultFileOptionCompress,
	}
}

// Validate проверяет корректность и семантическую непротиворечивость параметров файлового стока.
func (fo *FileOptions) Validate() error {
	if utils.IsNil(fo.factoryBuilder) {
		return errs.NewCommonError("factory builder is required", nil)
	}
	if _, err := ParseLevel(fo.Level.String()); err != nil {
		return errs.NewCommonError("log level parse failed", err)
	}
	if _, err := ParseFormat(fo.Format.String()); err != nil {
		return errs.NewCommonError("format parse failed", err)
	}
	if strings.TrimSpace(fo.FilePath) == "" {
		return errs.NewCommonError("file path is required", nil)
	}
	if fo.MaxSizeMb <= 0 {
		return errs.NewCommonError("max file size must be greater than 0", nil)
	}
	if fo.MaxAgeDays <= 0 {
		return errs.NewCommonError("max file age must be greater than 0", nil)
	}
	if fo.MaxBackups < 0 {
		return errs.NewCommonError("max file backup must be greater or equal 0", nil)
	}

	return nil
}

// =====================================================
// Fluent API
// =====================================================

// WithFileLevel устанавливает минимальный уровень логирования для файлового стока.
func WithFileLevel(level Level) FileOption {
	return func(fo *FileOptions) {
		fo.Level = level
	}
}

// WithFileFormat устанавливает формат сериализации записей (json или console) для файлового стока.
func WithFileFormat(format Format) FileOption {
	return func(fo *FileOptions) {
		fo.Format = format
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

// WithFileFactoryBuilder определяет factory builder
func WithFileFactoryBuilder(factoryBuilder func() SinkFactory) FileOption {
	return func(fo *FileOptions) {
		fo.factoryBuilder = factoryBuilder
	}
}
