package http

import (
	"net/http"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// ServerFactory валидирует параметры [ServerOptions] и создаёт сконфигурированный экземпляр [*http.Server].
func ServerFactory[T ServerOptionsHolder](opts T) (*http.Server, error) {
	log := logger.GetLogger("http factory")
	log.Debug("ServerFactory start")
	defer log.Debug("ServerFactory finish")

	if utils.IsNil(opts) {
		return nil, errs.NewTlCommonError("ServerFactory", "options not applied", nil)
	}
	if err := opts.Validate(); err != nil {
		return nil, errs.NewTlCommonError("ServerFactory", "invalid server options", err)
	}

	return &http.Server{
		Addr:              opts.GetOptions().Address,
		Handler:           opts.GetOptions().Router.GetRouter(),
		ReadTimeout:       opts.GetOptions().ReadTimeout,
		ReadHeaderTimeout: opts.GetOptions().ReadHeaderTimeout,
		WriteTimeout:      opts.GetOptions().WriteTimeout,
		IdleTimeout:       opts.GetOptions().IdleTimeout,
		MaxHeaderBytes:    opts.GetOptions().MaxHeaderBytes,
		TLSConfig:         opts.GetOptions().TLSConfig,
	}, nil
}

// ServerLaunch запускает прослушивание входящих соединений для переданного [*http.Server]
// в обычном (HTTP) или защищённом (HTTPS/TLS) режиме в соответствии с [ServerLaunchOptions].
//
// Блокирует вызывающую горутину до остановки сервера или возникновения сетевой ошибки.
func ServerLaunch(server *http.Server, opts *ServerLaunchOptions) error {
	log := logger.GetLogger("http launcher")
	log.Debug("ServerLaunch start")
	defer log.Debug("ServerLaunch finish")

	if utils.IsNil(server) {
		return errs.NewTlCommonError("ServerLaunch", "server is nil", nil)
	}

	launchOpts := NewServerLaunchOptions()
	if !utils.IsNil(opts) {
		launchOpts = opts
	} else {
		log.Warn("launch options not applied, using defaults")
	}

	if err := launchOpts.Validate(); err != nil {
		return errs.NewTlCommonError("ServerLaunch", "invalid launch options", err)
	}

	addrInfo := server.Addr
	if launchOpts.AddressInfo != "" && launchOpts.AddressInfo != DefaultServerLaunchAddressInfo {
		addrInfo = launchOpts.AddressInfo
	}

	if launchOpts.Secure {
		log.Infof("%s http secure listen at %s", launchOpts.RunnerInfo, addrInfo)
		return server.ListenAndServeTLS(launchOpts.CertificatePath, launchOpts.PrivateKeyPath)
	}

	log.Infof("%s http nonsecure listen at %s", launchOpts.RunnerInfo, addrInfo)
	return server.ListenAndServe()
}
