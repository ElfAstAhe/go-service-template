package interceptors

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"testing"

	pkgauth "github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/grpc/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

type stubGRPCAuthenticator struct {
	fn func(ctx context.Context, credentials any) (*pkgauth.Subject, error)
}

func (s *stubGRPCAuthenticator) Authenticate(ctx context.Context, credentials any) (*pkgauth.Subject, error) {
	return s.fn(ctx, credentials)
}

type mockServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (m *mockServerStream) Context() context.Context {
	return m.ctx
}

func newGRPCTestSubject(id string) *pkgauth.Subject {
	return pkgauth.NewSubject(id, id, pkgauth.SubjectUser, []string{"admin"}, nil)
}

func TestUnaryAuthInterceptor(t *testing.T) {
	userSubj := newGRPCTestSubject("u-1")

	t.Run("already authenticated in context skips providers", func(t *testing.T) {
		extractorCalled := false
		provider := &auth.GRPCAuthProvider{
			Scheme: "jwt",
			Extract: func(_ context.Context) (any, error) {
				extractorCalled = true
				return nil, nil
			},
			Authenticator: &stubGRPCAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
					t.Fatal("authenticator must not be called")
					return nil, nil
				},
			},
		}

		interceptor := UnaryAuthInterceptor([]*auth.GRPCAuthProvider{provider}, true, nil, nil)
		inCtx := pkgauth.WithSubject(context.Background(), userSubj)

		var gotSubj *pkgauth.Subject
		resp, err := interceptor(inCtx, "req", &grpc.UnaryServerInfo{FullMethod: "/svc.Test/Do"}, func(ctx context.Context, _ any) (any, error) {
			gotSubj, _ = pkgauth.FromContext(ctx)
			return "ok", nil
		})

		require.NoError(t, err)
		assert.Equal(t, "ok", resp)
		assert.False(t, extractorCalled)
		assert.Equal(t, userSubj, gotSubj)
	})

	t.Run("provider chain fallback and success injects subject", func(t *testing.T) {
		first := &auth.GRPCAuthProvider{
			Scheme: "basic",
			Extract: func(_ context.Context) (any, error) {
				return nil, errs.NewTlCredentialsNotFoundError("basic")
			},
			Authenticator: &stubGRPCAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
					t.Fatal("first authenticator must not be called")
					return nil, nil
				},
			},
		}

		second := &auth.GRPCAuthProvider{
			Scheme: "jwt",
			Extract: func(_ context.Context) (any, error) {
				return "valid-creds", nil
			},
			Authenticator: &stubGRPCAuthenticator{
				fn: func(_ context.Context, creds any) (*pkgauth.Subject, error) {
					assert.Equal(t, "valid-creds", creds)
					return userSubj, nil
				},
			},
		}

		providers := []*auth.GRPCAuthProvider{nil, first, {}, second}
		interceptor := UnaryAuthInterceptor(providers, true, nil, nil)
		providers[3] = nil

		var gotSubj *pkgauth.Subject
		resp, err := interceptor(context.Background(), "req", &grpc.UnaryServerInfo{FullMethod: "/svc.Test/Do"}, func(ctx context.Context, _ any) (any, error) {
			gotSubj, _ = pkgauth.FromContext(ctx)
			return "ok", nil
		})

		require.NoError(t, err)
		assert.Equal(t, "ok", resp)
		assert.Equal(t, userSubj, gotSubj)
	})

	t.Run("strict mode without credentials returns Unauthenticated", func(t *testing.T) {
		interceptor := UnaryAuthInterceptor(nil, true, nil, nil)

		_, err := interceptor(context.Background(), "req", &grpc.UnaryServerInfo{FullMethod: "/svc.Test/Private"}, func(_ context.Context, _ any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Error(t, err)
		assert.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("strict mode with matching skipAuth injects Guest", func(t *testing.T) {
		skipLogin := func(_ context.Context, fullMethod string) bool {
			return fullMethod == "/auth.v1.AuthService/Login"
		}
		interceptor := UnaryAuthInterceptor(nil, true, skipLogin, nil)

		var gotSubj *pkgauth.Subject
		resp, err := interceptor(context.Background(), "req", &grpc.UnaryServerInfo{FullMethod: "/auth.v1.AuthService/Login"}, func(ctx context.Context, _ any) (any, error) {
			gotSubj, _ = pkgauth.FromContext(ctx)
			return "logged-in", nil
		})

		require.NoError(t, err)
		assert.Equal(t, "logged-in", resp)
		assert.Equal(t, pkgauth.Guest, gotSubj)
	})

	t.Run("non-strict mode with expired token falls back to Guest", func(t *testing.T) {
		provider := &auth.GRPCAuthProvider{
			Scheme:  "jwt",
			Extract: func(_ context.Context) (any, error) { return "expired-token", nil },
			Authenticator: &stubGRPCAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
					return nil, errors.New("token expired")
				},
			},
		}

		interceptor := UnaryAuthInterceptor([]*auth.GRPCAuthProvider{provider}, false, nil, nil)

		var gotSubj *pkgauth.Subject
		resp, err := interceptor(context.Background(), "req", &grpc.UnaryServerInfo{FullMethod: "/svc.Test/Public"}, func(ctx context.Context, _ any) (any, error) {
			gotSubj, _ = pkgauth.FromContext(ctx)
			return "ok", nil
		})

		require.NoError(t, err)
		assert.Equal(t, "ok", resp)
		assert.Equal(t, pkgauth.Guest, gotSubj)
	})

	t.Run("strict mode with failed authentication invokes custom errHandler", func(t *testing.T) {
		wantErr := errors.New("bad token")
		provider := &auth.GRPCAuthProvider{
			Scheme:  "jwt",
			Extract: func(_ context.Context) (any, error) { return "bad-creds", nil },
			Authenticator: &stubGRPCAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
					return nil, wantErr
				},
			},
		}

		customErrHandler := func(_ context.Context, fullMethod string, err error) error {
			assert.Equal(t, "/svc.Test/Secret", fullMethod)
			assert.ErrorIs(t, err, wantErr)
			return status.Error(codes.PermissionDenied, "custom denied")
		}

		interceptor := UnaryAuthInterceptor([]*auth.GRPCAuthProvider{provider}, true, nil, customErrHandler)

		resp, err := interceptor(context.Background(), "req", &grpc.UnaryServerInfo{FullMethod: "/svc.Test/Secret"}, func(_ context.Context, _ any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, codes.PermissionDenied, status.Code(err))
	})
}

func TestStreamAuthInterceptor(t *testing.T) {
	userSubj := newGRPCTestSubject("u-stream")

	t.Run("success authentication injects subject into wrapped stream context", func(t *testing.T) {
		provider := &auth.GRPCAuthProvider{
			Scheme:  "jwt",
			Extract: func(_ context.Context) (any, error) { return "stream-creds", nil },
			Authenticator: &stubGRPCAuthenticator{
				fn: func(_ context.Context, creds any) (*pkgauth.Subject, error) {
					assert.Equal(t, "stream-creds", creds)
					return userSubj, nil
				},
			},
		}

		interceptor := StreamAuthInterceptor([]*auth.GRPCAuthProvider{provider}, true, nil, nil)
		stream := &mockServerStream{ctx: context.Background()}

		var gotSubj *pkgauth.Subject
		err := interceptor(nil, stream, &grpc.StreamServerInfo{FullMethod: "/svc.Test/Stream"}, func(_ any, ss grpc.ServerStream) error {
			gotSubj, _ = pkgauth.FromContext(ss.Context())
			return nil
		})

		require.NoError(t, err)
		assert.Equal(t, userSubj, gotSubj)
	})

	t.Run("strict mode without credentials returns Unauthenticated", func(t *testing.T) {
		interceptor := StreamAuthInterceptor(nil, true, nil, nil)
		stream := &mockServerStream{ctx: context.Background()}

		err := interceptor(nil, stream, &grpc.StreamServerInfo{FullMethod: "/svc.Test/Stream"}, func(_ any, _ grpc.ServerStream) error {
			t.Fatal("handler must not be called")
			return nil
		})

		require.Error(t, err)
		assert.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("skipped stream method injects Guest", func(t *testing.T) {
		skipStream := func(_ context.Context, fullMethod string) bool {
			return fullMethod == "/svc.Test/PublicStream"
		}
		interceptor := StreamAuthInterceptor(nil, true, skipStream, nil)
		stream := &mockServerStream{ctx: context.Background()}

		var gotSubj *pkgauth.Subject
		err := interceptor(nil, stream, &grpc.StreamServerInfo{FullMethod: "/svc.Test/PublicStream"}, func(_ any, ss grpc.ServerStream) error {
			gotSubj, _ = pkgauth.FromContext(ss.Context())
			return nil
		})

		require.NoError(t, err)
		assert.Equal(t, pkgauth.Guest, gotSubj)
	})
}

func TestGRPCExtractors(t *testing.T) {
	t.Run("NewGRPCBasicExtractor", func(t *testing.T) {
		extract := auth.NewGRPCBasicExtractor("")

		_, err := extract(context.Background())
		_, isNotFound := errors.AsType[*errs.TlCredentialsNotFoundError](err)
		assert.True(t, isNotFound)

		encoded := base64.StdEncoding.EncodeToString([]byte("svc-user:svc-pass"))
		md := metadata.Pairs("authorization", "Basic "+encoded)
		ctx := metadata.NewIncomingContext(context.Background(), md)

		creds, err := extract(ctx)
		require.NoError(t, err)
		assert.Equal(t, &pkgauth.BasicCredentials{Username: "svc-user", Password: "svc-pass"}, creds)
	})

	t.Run("NewGRPCCertExtractor", func(t *testing.T) {
		extract := auth.NewGRPCCertExtractor()

		_, err := extract(context.Background())
		_, isNotFound := errors.AsType[*errs.TlCredentialsNotFoundError](err)
		assert.True(t, isNotFound)

		cert := &x509.Certificate{Subject: pkix.Name{CommonName: "audit-client"}}
		p := &peer.Peer{
			AuthInfo: credentials.TLSInfo{
				State: tls.ConnectionState{
					PeerCertificates: []*x509.Certificate{cert},
				},
			},
		}
		ctx := peer.NewContext(context.Background(), p)

		creds, err := extract(ctx)
		require.NoError(t, err)
		assert.Equal(t, &pkgauth.CertCredentials{Certificate: cert}, creds)
	})
}
