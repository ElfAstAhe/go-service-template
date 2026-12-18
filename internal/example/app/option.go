package app

import (
	"github.com/ElfAstAhe/go-service-template/internal/example/config"
)

type Option func(*Application)

func WithConfig(conf *config.Config) Option {
	return func(app *Application) {
		app.conf = conf
	}
}
