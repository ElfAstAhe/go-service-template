package interceptors

import (
	"context"
	"errors"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrCredentialsNotFound сигнализирует конвейеру, что в gRPC-контексте отсутствуют
// учётные данные для данного способа аутентификации.
var ErrCredentialsNotFound = errors.New("credentials not found in grpc context")

// GRPCCredentialsExtractor извлекает сырые учётные данные из входящего gRPC-контекста.
type GRPCCredentialsExtractor func(ctx context.Context) (any, error)

// GRPCAuthProvider связывает извлечение кредов из gRPC-контекста и их проверку через auth.Authenticator.
type GRPCAuthProvider struct {
	Extract       GRPCCredentialsExtractor
	Authenticator auth.Authenticator
}

// GRPCAuthErrorHandler позволяет кастомизировать преобразование ошибки аутентификации в gRPC status.
type GRPCAuthErrorHandler func(ctx context.Context, err error) error

// AuthUnaryInterceptor создаёт gRPC UnaryServerInterceptor для аутентификации запросов.
func AuthUnaryInterceptor(
	providers []GRPCAuthProvider,
	strict bool,
	errHandler GRPCAuthErrorHandler,
) grpc.UnaryServerInterceptor {
	if errHandler == nil {
		errHandler = defaultGRPCAuthErrorHandler
	}

	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		authCtx, err := authenticateGRPCContext(ctx, providers, strict)
		if err != nil {
			return nil, errHandler(ctx, err)
		}

		return handler(authCtx, req)
	}
}

// AuthStreamInterceptor создаёт gRPC StreamServerInterceptor для аутентификации потоковых вызовов.
func AuthStreamInterceptor(
	providers []GRPCAuthProvider,
	strict bool,
	errHandler GRPCAuthErrorHandler,
) grpc.StreamServerInterceptor {
	if errHandler == nil {
		errHandler = defaultGRPCAuthErrorHandler
	}

	return func(
		srv any,
		ss grpc.ServerStream,
		_ *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx := ss.Context()
		authCtx, err := authenticateGRPCContext(ctx, providers, strict)
		if err != nil {
			return errHandler(ctx, err)
		}

		return handler(srv, &serverStream{
			ServerStream: ss,
			ctx:          authCtx,
		})
	}
}

func authenticateGRPCContext(
	ctx context.Context,
	providers []GRPCAuthProvider,
	strict bool,
) (context.Context, error) {
	// Если субъект уже установлен выше по цепочке — просто пропускаем дальше
	if subj, err := auth.FromContext(ctx); err == nil && subj != nil && subj.IsAuthenticated() {
		return ctx, nil
	}

	for _, p := range providers {
		if utils.IsNil(p.Extract) || utils.IsNil(p.Authenticator) {
			continue
		}

		creds, err := p.Extract(ctx)
		if err != nil {
			if errors.Is(err, ErrCredentialsNotFound) {
				continue
			}
			return nil, err
		}

		subject, err := p.Authenticator.Authenticate(ctx, creds)
		if err != nil {
			return nil, err
		}

		return auth.WithSubject(ctx, subject), nil
	}

	if strict {
		return nil, errs.NewUtlAuthError("authentication credentials required", nil)
	}

	return auth.WithSubject(ctx, auth.Guest), nil
}

func defaultGRPCAuthErrorHandler(_ context.Context, err error) error {
	return status.Error(codes.Unauthenticated, err.Error())
}
