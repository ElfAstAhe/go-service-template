package zap

import (
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
)

type FileFactory struct {
	opts *v2.FileOptions
}

var _ v2.SinkFactory = (*FileFactory)(nil)

func NewFileFactory(opts *v2.FileOptions) *FileFactory {
	return &FileFactory{
		opts: opts,
	}
}

func (ff *FileFactory) Validate() error {
	//TODO implement me
	panic("implement me")
}

func (ff *FileFactory) Build() (v2.Sink, error) {
	//TODO implement me
	panic("implement me")
}

func FileFactoryBuilder(options ...v2.FileOption) *FileFactory {
	opts := v2.NewFileOptions()
	for _, opt := range options {
		opt(opts)
	}

	return NewFileFactory(opts)
}
