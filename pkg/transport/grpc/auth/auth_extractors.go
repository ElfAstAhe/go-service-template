package auth

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	pkghlpjwt "github.com/ElfAstAhe/go-service-template/pkg/helper/jwt"
	"github.com/ElfAstAhe/go-service-template/pkg/utils"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

// ====================================================================
// Готовые gRPC-экстракторы под JWT, Basic и Cert (mTLS)
// ====================================================================

// NewGRPCJWTExtractor адаптирует [pkghlpjwt.GRPCExtractor] под конвейер gRPC-аутентификации.
func NewGRPCJWTExtractor(extractor *pkghlpjwt.GRPCExtractor, metadataKey string) GRPCCredentialsExtractor {
	if strings.TrimSpace(metadataKey) == "" {
		metadataKey = auth.DefaultMetadataName
	}

	return func(ctx context.Context) (any, error) {
		if utils.IsNil(extractor) {
			return nil, errs.NewInvalidArgumentError("extractor", "is required")
		}

		token, err := extractor.TokenFromContext(ctx, metadataKey)
		if err != nil {
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("jwt", err)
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
		values := metadata.ValueFromIncomingContext(ctx, metadataKey)
		if len(values) == 0 {
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("basic", errs.NewCommonError("metadata is empty", nil))
		}

		username, password, ok := parseBasicAuthHeader(values[0])
		if !ok {
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("basic", errs.NewCommonError("basic auth required", nil))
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
		if !ok || utils.IsNil(p) || utils.IsNil(p.AuthInfo) {
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("cert", errs.NewCommonError("auth info absent", nil))
		}

		var certs []*x509.Certificate
		switch info := p.AuthInfo.(type) {
		case credentials.TLSInfo:
			certs = info.State.PeerCertificates
		case *credentials.TLSInfo:
			if !utils.IsNil(info) {
				certs = info.State.PeerCertificates
			}
		default:
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("cert", errs.NewCommonError(fmt.Sprintf("unsupported AuthInfo type [%s]", p.AuthInfo.AuthType()), nil))
		}

		if len(certs) == 0 {
			return nil, errs.NewTlCredentialsNotFoundErrorWithError("cert", errs.NewCommonError("cert array is empty", nil))
		}

		return &auth.CertCredentials{
			Certificate: certs[0],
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
