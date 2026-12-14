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

// BuildAuthSkipFunc формирует функцию-предикат пропуска аутентификации на основе списков
// публичных (nonSecure) и защищённых (secure) матчеров путей [PathMatchers].
//
// Логика принятия решения (возвращает true, если аутентификацию для запроса нужно пропустить):
//  1. Если путь совпал с nonSecure — возвращает true (явное исключение из проверки).
//  2. Если задан secure (режим whitelist защищённых путей) — возвращает true для всех путей вне secure.
//  3. Если оба параметра пусты или nil — возвращает nil.
func BuildAuthSkipFunc(nonSecure, secure *PathMatchers) func(*http.Request) bool {
	hasNonSecure := !utils.IsNil(nonSecure) && len(nonSecure.WatchPaths) > 0
	hasSecure := !utils.IsNil(secure) && len(secure.WatchPaths) > 0

	if !hasNonSecure && !hasSecure {
		return nil
	}

	return func(r *http.Request) bool {
		if r == nil || r.URL == nil {
			return false
		}

		if hasNonSecure && nonSecure.Match(r.Method, r.URL.Path) {
			return true
		}

		if hasSecure {
			return !secure.Match(r.Method, r.URL.Path)
		}

		return false
	}
}

// BuildDefaultNonSecurePathMatchers возвращает набор стандартных матчеров путей [*PathMatcher]
// для публичных системных проб (/startupz, /livez, /readyz), не требующих аутентификации.
// Поддерживает методы GET и HEAD, используемые оркестраторами и балансировщиками нагрузки.
func BuildDefaultNonSecurePathMatchers() []*PathMatcher {
	return []*PathMatcher{
		NewPathMatcher(http.MethodGet, DefaultMountPathStartupz, DefaultMountPathPatternStartupz),
		NewPathMatcher(http.MethodHead, DefaultMountPathStartupz, DefaultMountPathPatternStartupz),
		NewPathMatcher(http.MethodGet, DefaultMountPathLivez, DefaultMountPathPatternLivez),
		NewPathMatcher(http.MethodHead, DefaultMountPathLivez, DefaultMountPathPatternLivez),
		NewPathMatcher(http.MethodGet, DefaultMountPathReadyz, DefaultMountPathPatternReadyz),
		NewPathMatcher(http.MethodHead, DefaultMountPathReadyz, DefaultMountPathPatternReadyz),
	}
}

// BuildDefaultSecurePathMatchers возвращает набор стандартных матчеров путей [*PathMatcher]
// для защищённых системных эндпоинтов (/debug, /swagger, /status, /metrics),
// требующих обязательной аутентификации перед проверкой ролей RBAC.
func BuildDefaultSecurePathMatchers() []*PathMatcher {
	return []*PathMatcher{
		NewPathMatcher(http.MethodGet, DefaultMountPathDebug, DefaultMountPathPatternDebug),
		NewPathMatcher(http.MethodPost, DefaultMountPathDebug, DefaultMountPathPatternDebug),
		NewPathMatcher(http.MethodGet, DefaultMountPathSwagger, DefaultMountPathPatternSwagger),
		NewPathMatcher(http.MethodGet, DefaultMountPathStatus, DefaultMountPathPatternStatus),
		NewPathMatcher(http.MethodGet, DefaultMountPathMetrics, DefaultMountPathPatternMetrics),
	}
}
