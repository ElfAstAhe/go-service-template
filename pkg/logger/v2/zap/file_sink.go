package zap

import (
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	v2 "github.com/ElfAstAhe/go-service-template/pkg/logger/v2"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type FileSink struct {
	opts       *FileOptions
	fileLogger *lumberjack.Logger
	core       zapcore.Core
}

var _ v2.Sink = (*FileSink)(nil)
var _ coreProvider = (*FileSink)(nil)

func NewFileSink(opts *FileOptions) (*FileSink, error) {
	if utils.IsNil(opts) {
		return nil, errs.NewInvalidArgumentError("opts", "is required")
	}

	return &FileSink{
		opts: opts,
	}, nil
}

func (fs *FileSink) Initialize() error {
	// level
	lvl, err := zap.ParseAtomicLevel(fs.opts.Level.String())
	if err != nil {
		return errs.NewCommonError("log level parse failed", err)
	}
	// encoder config
	encConf, err := mapEnvToEncoderConfig(fs.opts.Env)
	if err != nil {
		return errs.NewCommonError("env to encoder conf sink init failed", err)
	}
	// time encoder
	timeEncoder, err := getTimeEncoder(fs.opts.TimeEncoder)
	if err != nil {
		return errs.NewCommonError("get time encoder failed", err)
	}
	encConf.EncodeTime = timeEncoder
	encConf.EncodeLevel = zapcore.CapitalLevelEncoder
	// encoder
	enc := zapcore.NewConsoleEncoder(*encConf)
	// file logger
	fs.fileLogger = &lumberjack.Logger{
		Filename:   fs.opts.FilePath,
		MaxSize:    fs.opts.MaxSizeMb,
		MaxAge:     fs.opts.MaxAgeDays,
		MaxBackups: fs.opts.MaxBackups,
		LocalTime:  fs.opts.BackupsLocalTime,
		Compress:   fs.opts.Compress,
	}
	// write syncer
	ws := zapcore.AddSync(fs.fileLogger)
	// instance
	fs.core = zapcore.NewCore(enc, ws, lvl)

	return nil
}

func (fs *FileSink) Core() zapcore.Core {
	return fs.core
}

func (fs *FileSink) Close() error {
	var syncErr, closeErr error
	if !utils.IsNil(fs.core) {
		syncErr = fs.core.Sync()
	}
	if !utils.IsNil(fs.fileLogger) {
		closeErr = fs.fileLogger.Close()
	}
	if err := errors.Join(syncErr, closeErr); err != nil {
		return errs.NewCommonError("file sink close failed", err)
	}

	return nil
}
