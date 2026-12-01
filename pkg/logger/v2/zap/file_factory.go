package zap

import (
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
)

type FileFactory struct {
	opts *FileOptions
}

var _ v2.SinkFactory = (*FileFactory)(nil)

func (ff *FileFactory) Validate() error {
	if err := ff.opts.Validate(); err != nil {
		return errs.NewCommonError("options validation failed", err)
	}

	return nil
}

func (ff *FileFactory) Build() (v2.Sink, error) {
	inst, err := NewFileSink(ff.opts)
	if err != nil {
		return nil, errs.NewCommonError("build file sink failed", err)
	}

	return inst, nil
}

func FileFactoryBuilder(options ...FileOption) *FileFactory {
	opts := NewFileOptions()
	for _, opt := range options {
		opt(opts)
	}

	return &FileFactory{opts: opts}
}
