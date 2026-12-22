package interceptors

import (
	"context"
	"errors"

	pkgauth "github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/logger"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/grpc/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	middleware "github.com/grpc-ecosystem/go-grpc-middleware/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GRPCAuthSkipFunc определяет сигнатуру предиката исключения RPC-вызова из строгой аутентификации.
// Возвращает true, если запрос без учётных данных допускается как [pkgauth.Guest].
type GRPCAuthSkipFunc func(ctx context.Context, fullMethod string) bool

// GRPCAuthErrorHandler позволяет кастомизировать возвращаемую gRPC-ошибку при отказе аутентификации.
type GRPCAuthErrorHandler func(ctx context.Context, fullMethod string, err error) error

// UnaryAuthInterceptor создает gRPC UnaryServerInterceptor для аутентификации входящих запросов.
//
// Последовательно опрашивает провайдеры из providers для извлечения субъекта и прокидывает его через [pkgauth.WithSubject].
// Если аутентификация не выполнена:
//   - в строгом режиме (strict == true и skipAuth вернул false/nil) возвращает ошибку через errHandler;
//   - в нестрогом режиме (strict == false или skipAuth вернул true) устанавливает [pkgauth.Guest] и пропускает вызов дальше.
func UnaryAuthInterceptor(
	providers []*auth.GRPCAuthProvider,
	strict bool,
	skipAuth GRPCAuthSkipFunc,
	errHandler GRPCAuthErrorHandler,
) grpc.UnaryServerInterceptor {
	log := logger.GetLogger("unary auth interceptor")
	if utils.IsNil(errHandler) {
		errHandler = defaultGRPCAuthErrorHandler
	}

	chain := filterValidGRPCProviders(providers)

	log.Infof("supported auth providers: %v", len(chain))
	for _, prov := range chain {
		log.Infof("support auth provider %s", prov.Scheme)
	}

	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		log.Debug("interceptor started")
		defer log.Debug("interceptor finished")

		fullMethod := ""
		if !utils.IsNil(info) {
			fullMethod = info.FullMethod
		}

		authCtx, err := authenticateGRPCContext(ctx, log, chain, fullMethod, strict, skipAuth, errHandler)
		if err != nil {
			return nil, err
		}

		return handler(authCtx, req)
	}
}

// StreamAuthInterceptor создает gRPC StreamServerInterceptor для аутентификации потоковых RPC-вызовов.
func StreamAuthInterceptor(
	providers []*auth.GRPCAuthProvider,
	strict bool,
	skipAuth GRPCAuthSkipFunc,
	errHandler GRPCAuthErrorHandler,
) grpc.StreamServerInterceptor {
	log := logger.GetLogger("stream auth interceptor")

	if utils.IsNil(errHandler) {
		errHandler = defaultGRPCAuthErrorHandler
	}

	chain := filterValidGRPCProviders(providers)

	log.Infof("supported auth providers: %v", len(chain))
	for _, prov := range chain {
		log.Infof("support auth provider %s", prov.Scheme)
	}

	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		log.Debug("interceptor started")
		defer log.Debug("interceptor finished")

		fullMethod := ""
		if !utils.IsNil(info) {
			fullMethod = info.FullMethod
		}

		authCtx, err := authenticateGRPCContext(ss.Context(), log, chain, fullMethod, strict, skipAuth, errHandler)
		if err != nil {
			return err
		}

		return handler(srv, &middleware.WrappedServerStream{
			ServerStream:   ss,
			WrappedContext: authCtx,
		})
	}
}

func authenticateGRPCContext(
	ctx context.Context,
	log logger.Logger,
	chain []*auth.GRPCAuthProvider,
	fullMethod string,
	strict bool,
	skipAuth GRPCAuthSkipFunc,
	errHandler GRPCAuthErrorHandler,
) (context.Context, error) {
	// 1. Если субъект уже установлен выше по цепочке — пропускаем дальше
	subj, err := pkgauth.FromContext(ctx)
	if err == nil && !utils.IsNil(subj) && subj.IsAuthenticated() {
		return ctx, nil
	}

	allowGuest := !strict || (!utils.IsNil(skipAuth) && skipAuth(ctx, fullMethod))

	// 2. Пытаемся аутентифицировать запрос через цепочку провайдеров
	for _, p := range chain {
		creds, err := p.Extract(ctx)
		if err != nil {
			if _, ok := errors.AsType[*errs.TlCredentialsNotFoundError](err); ok {
				continue
			}
			if allowGuest {
				log.Debugf("credentials extraction failed in non-strict mode [%s], fallback to guest: %v", fullMethod, err)
				break
			}
			log.Debugf("credentials extraction failed [%s]: %v", fullMethod, err)
			return nil, errHandler(ctx, fullMethod, err)
		}

		subject, err := p.Authenticator.Authenticate(ctx, creds)
		if err != nil {
			if allowGuest {
				log.Debugf("authentication failed in non-strict mode [%s], fallback to guest: %v", fullMethod, err)
				break
			}
			log.Debugf("authentication failed [%s]: %v", fullMethod, err)
			return nil, errHandler(ctx, fullMethod, err)
		}
		if utils.IsNil(subject) {
			if allowGuest {
				log.Warnf("authenticator returned nil subject in non-strict mode [%s], fallback to guest", fullMethod)
				break
			}
			log.Warnf("authenticator returned nil subject [%s]", fullMethod)
			return nil, errHandler(ctx, fullMethod, errs.NewUtlAuthError("authenticator returned nil subject", nil))
		}

		return pkgauth.WithSubject(ctx, subject), nil
	}

	// 3. Аутентификация не выполнена: решаем, пускать ли гостя
	if !allowGuest {
		log.Debugf("authentication credentials required [%s]", fullMethod)
		return nil, errHandler(ctx, fullMethod, errs.NewUtlAuthError("authentication credentials required", nil))
	}

	return pkgauth.WithSubject(ctx, pkgauth.Guest), nil
}

func filterValidGRPCProviders(providers []*auth.GRPCAuthProvider) []*auth.GRPCAuthProvider {
	chain := make([]*auth.GRPCAuthProvider, 0, len(providers))
	for _, p := range providers {
		if !utils.IsNil(p) && !utils.IsNil(p.Extract) && !utils.IsNil(p.Authenticator) {
			chain = append(chain, p)
		}
	}

	return chain
}

func defaultGRPCAuthErrorHandler(_ context.Context, _ string, _ error) error {
	return status.Error(codes.Unauthenticated, "unauthenticated")
}
