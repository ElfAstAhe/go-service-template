package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	pkgauth "github.com/ElfAstAhe/go-service-template/pkg/auth"
	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/ElfAstAhe/go-service-template/pkg/transport/http/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubAuthenticator struct {
	fn func(ctx context.Context, credentials any) (*pkgauth.Subject, error)
}

func (s *stubAuthenticator) Authenticate(ctx context.Context, credentials any) (*pkgauth.Subject, error) {
	return s.fn(ctx, credentials)
}

func newAuthenticatedSubject(id string) *pkgauth.Subject {
	return pkgauth.NewSubject(id, id, pkgauth.SubjectUser, nil, nil)
}

func TestAuthMiddleware_AlreadyAuthenticatedInContext(t *testing.T) {
	existing := newAuthenticatedSubject("user-42")
	extractorCalled := false

	provider := &auth.HTTPAuthProvider{
		Scheme: "Bearer",
		Extract: func(_ *http.Request) (any, error) {
			extractorCalled = true
			return nil, nil
		},
		Authenticator: &stubAuthenticator{
			fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
				t.Fatal("authenticator must not be called")
				return nil, nil
			},
		},
	}

	var gotSubject *pkgauth.Subject
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		gotSubject, err = pkgauth.FromContext(r.Context())
		require.NoError(t, err)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/items", nil)
	req = req.WithContext(pkgauth.WithSubject(req.Context(), existing))
	rec := httptest.NewRecorder()

	AuthMiddleware([]*auth.HTTPAuthProvider{provider}, true, nil, nil)(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.False(t, extractorCalled)
	assert.Equal(t, existing, gotSubject)
}

func TestAuthMiddleware_ProviderChainFallbackAndSuccess(t *testing.T) {
	expectedSubj := newAuthenticatedSubject("jwt-user")

	first := &auth.HTTPAuthProvider{
		Scheme: "Basic",
		Extract: func(_ *http.Request) (any, error) {
			return nil, errs.NewTlCredentialsNotFoundError("basic")
		},
		Authenticator: &stubAuthenticator{
			fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
				t.Fatal("first authenticator should not be called")
				return nil, nil
			},
		},
	}

	second := &auth.HTTPAuthProvider{
		Scheme: "Bearer",
		Extract: func(r *http.Request) (any, error) {
			return r.Header.Get("Authorization"), nil
		},
		Authenticator: &stubAuthenticator{
			fn: func(_ context.Context, creds any) (*pkgauth.Subject, error) {
				assert.Equal(t, "Bearer valid-token", creds)
				return expectedSubj, nil
			},
		},
	}

	providers := []*auth.HTTPAuthProvider{nil, first, {}, second}
	mw := AuthMiddleware(providers, true, nil, nil)
	providers[3] = nil

	var gotSubject *pkgauth.Subject
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		gotSubject, err = pkgauth.FromContext(r.Context())
		require.NoError(t, err)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()

	mw(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, expectedSubj, gotSubject)
}

func TestAuthMiddleware_NoCredentialsModesAndWWWAuthenticate(t *testing.T) {
	notFoundJWT := &auth.HTTPAuthProvider{
		Scheme: "Bearer",
		Extract: func(_ *http.Request) (any, error) {
			return nil, errs.NewTlCredentialsNotFoundError("jwt")
		},
		Authenticator: &stubAuthenticator{
			fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) { return nil, nil },
		},
	}
	notFoundBasic := &auth.HTTPAuthProvider{
		Scheme: "Basic",
		Extract: func(_ *http.Request) (any, error) {
			return nil, errs.NewTlCredentialsNotFoundError("basic")
		},
		Authenticator: &stubAuthenticator{
			fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) { return nil, nil },
		},
	}
	duplicateBearer := &auth.HTTPAuthProvider{
		Scheme: "Bearer",
		Extract: func(_ *http.Request) (any, error) {
			return nil, errs.NewTlCredentialsNotFoundError("jwt-cookie")
		},
		Authenticator: &stubAuthenticator{
			fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) { return nil, nil },
		},
	}

	t.Run("strict without skipAuth returns 401 with deduplicated WWW-Authenticate", func(t *testing.T) {
		nextCalled := false
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			nextCalled = true
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/private", nil)
		rec := httptest.NewRecorder()

		providers := []*auth.HTTPAuthProvider{notFoundJWT, notFoundBasic, duplicateBearer}
		AuthMiddleware(providers, true, nil, nil)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, "Bearer, Basic", rec.Header().Get("WWW-Authenticate"))
		assert.False(t, nextCalled)
	})

	t.Run("strict with matching skipAuth sets Guest", func(t *testing.T) {
		var gotSubject *pkgauth.Subject
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var err error
			gotSubject, err = pkgauth.FromContext(r.Context())
			require.NoError(t, err)
			w.WriteHeader(http.StatusOK)
		})

		skipPublic := func(r *http.Request) bool { return r.URL.Path == "/api/v1/login" }

		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware([]*auth.HTTPAuthProvider{notFoundJWT}, true, skipPublic, nil)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, pkgauth.Guest, gotSubject)
	})

	t.Run("non-strict without credentials sets Guest", func(t *testing.T) {
		var gotSubject *pkgauth.Subject
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var err error
			gotSubject, err = pkgauth.FromContext(r.Context())
			require.NoError(t, err)
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware([]*auth.HTTPAuthProvider{notFoundJWT}, false, nil, nil)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, pkgauth.Guest, gotSubject)
	})
}

func TestAuthMiddleware_ErrorsAndNonStrictFallback(t *testing.T) {
	t.Run("extractor error invokes custom errHandler with WWW-Authenticate", func(t *testing.T) {
		wantErr := errors.New("malformed header")
		provider := &auth.HTTPAuthProvider{
			Scheme:  "Bearer",
			Extract: func(_ *http.Request) (any, error) { return nil, wantErr },
			Authenticator: &stubAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) { return nil, nil },
			},
		}

		var handledErr error
		customErrHandler := func(w http.ResponseWriter, _ *http.Request, err error) {
			handledErr = err
			w.WriteHeader(http.StatusTeapot)
		}

		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			t.Fatal("next must not be called")
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/private", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware([]*auth.HTTPAuthProvider{provider}, true, nil, customErrHandler)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusTeapot, rec.Code)
		assert.Equal(t, "Bearer", rec.Header().Get("WWW-Authenticate"))
		assert.ErrorIs(t, handledErr, wantErr)
	})

	t.Run("authenticator error on strict route returns 401", func(t *testing.T) {
		provider := &auth.HTTPAuthProvider{
			Scheme:  "Bearer",
			Extract: func(_ *http.Request) (any, error) { return "expired-token", nil },
			Authenticator: &stubAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
					return nil, errors.New("token expired")
				},
			},
		}

		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			t.Fatal("next must not be called")
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/private", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware([]*auth.HTTPAuthProvider{provider}, true, nil, nil)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, "Bearer", rec.Header().Get("WWW-Authenticate"))
	})

	t.Run("authenticator nil subject returns 401", func(t *testing.T) {
		provider := &auth.HTTPAuthProvider{
			Scheme:  "Bearer",
			Extract: func(_ *http.Request) (any, error) { return "some-token", nil },
			Authenticator: &stubAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) { return nil, nil },
			},
		}

		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			t.Fatal("next must not be called")
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/private", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware([]*auth.HTTPAuthProvider{provider}, true, nil, nil)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, "Bearer", rec.Header().Get("WWW-Authenticate"))
	})

	t.Run("expired token in non-strict mode falls back to Guest", func(t *testing.T) {
		provider := &auth.HTTPAuthProvider{
			Scheme:  "Bearer",
			Extract: func(_ *http.Request) (any, error) { return "expired-token", nil },
			Authenticator: &stubAuthenticator{
				fn: func(_ context.Context, _ any) (*pkgauth.Subject, error) {
					return nil, errors.New("token expired")
				},
			},
		}

		var gotSubject *pkgauth.Subject
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var err error
			gotSubject, err = pkgauth.FromContext(r.Context())
			require.NoError(t, err)
			w.WriteHeader(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/public-feed", nil)
		rec := httptest.NewRecorder()

		AuthMiddleware([]*auth.HTTPAuthProvider{provider}, false, nil, nil)(next).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, pkgauth.Guest, gotSubject)
	})
}
