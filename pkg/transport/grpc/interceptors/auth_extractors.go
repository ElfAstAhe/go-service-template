package interceptors

import (
	"context"
	"encoding/base64"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	pkghlpjwt "github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

// ====================================================================
// Готовые gRPC-экстракторы под JWT, Basic и Cert (mTLS)
// ====================================================================

// NewGRPCJWTExtractor адаптирует pkghlpjwt.GRPCExtractor под конвейер gRPC-аутентификации.
func NewGRPCJWTExtractor(extractor *pkghlpjwt.GRPCExtractor, metadataKey string) GRPCCredentialsExtractor {
	return func(ctx context.Context) (any, error) {
		token, err := extractor.TokenFromContext(ctx, metadataKey)
		if err != nil {
			return nil, ErrCredentialsNotFound
		}

		return &auth.JWTCredentials{
			Token: token,
		}, nil
	}
}

// NewGRPCBasicExtractor извлекает логин и пароль из gRPC metadata ("authorization: Basic <base64>").
func NewGRPCBasicExtractor(metadataKey string) GRPCCredentialsExtractor {
	if strings.TrimSpace(metadataKey) == "" {
		metadataKey = auth.DefaultMetadataName
	}

	return func(ctx context.Context) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, ErrCredentialsNotFound
		}

		values := md.Get(metadataKey)
		if len(values) == 0 {
			return nil, ErrCredentialsNotFound
		}

		username, password, ok := parseBasicAuthHeader(values[0])
		if !ok {
			return nil, ErrCredentialsNotFound
		}

		return &auth.BasicCredentials{
			Username: username,
			Password: password,
		}, nil
	}
}

// NewGRPCCertExtractor извлекает проверенный клиентский TLS-сертификат из gRPC peer.
func NewGRPCCertExtractor() GRPCCredentialsExtractor {
	return func(ctx context.Context) (any, error) {
		p, ok := peer.FromContext(ctx)
		if !ok || utils.IsNil(p.AuthInfo) {
			return nil, ErrCredentialsNotFound
		}

		tlsInfo, ok := p.AuthInfo.(credentials.TLSInfo)
		if !ok || len(tlsInfo.State.PeerCertificates) == 0 {
			return nil, ErrCredentialsNotFound
		}

		return &auth.CertCredentials{
			Certificate: tlsInfo.State.PeerCertificates[0],
		}, nil
	}
}

func parseBasicAuthHeader(authHeader string) (username, password string, ok bool) {
	const prefix = auth.DefaultBasicPrefix
	if len(authHeader) < len(prefix) || !strings.EqualFold(authHeader[:len(prefix)], prefix) {
		return "", "", false
	}

	decoded, err := base64.StdEncoding.DecodeString(authHeader[len(prefix):])
	if err != nil {
		return "", "", false
	}

	cs := string(decoded)
	username, password, ok = strings.Cut(cs, ":")
	if !ok {
		return "", "", false
	}

	return username, password, true
}
