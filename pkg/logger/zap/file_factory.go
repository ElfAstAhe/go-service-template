package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// FileFactory конфигурирует и создаёт экземпляры файлового приёмника логов [FileSink].
type FileFactory struct {
	opts *FileOptions
}

var _ logger.SinkFactory = (*FileFactory)(nil)

// FileFactoryBuilder создаёт экземпляр [FileFactory], применяя переданные функциональные опции [FileOption]
// поверх конфигурации по умолчанию.
func FileFactoryBuilder(options ...FileOption) *FileFactory {
	opts := NewFileOptions()
	for _, opt := range options {
		if opt != nil {
			opt(opts)
		}
	}

	return &FileFactory{opts: opts}
}

// Validate проверяет корректность параметров конфигурации файлового приёмника.
func (ff *FileFactory) Validate() error {
	if utils.IsNil(ff.opts) {
		return errs.NewInvalidArgumentError("opts", "is required")
	}
	if err := ff.opts.Validate(); err != nil {
		return errs.NewCommonError("options validation failed", err)
	}

	return nil
}

// Build валидирует конфигурацию и создаёт новый неинициализированный экземпляр [FileSink].
func (ff *FileFactory) Build() (logger.Sink, error) {
	if err := ff.Validate(); err != nil {
		return nil, errs.NewCommonError("build file sink failed", err)
	}

	inst, err := NewFileSink(ff.opts)
	if err != nil {
		return nil, errs.NewCommonError("build file sink failed", err)
	}

	return inst, nil
}
