package test

import (
	"net/http"
	"testing"

	http2 "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/stretchr/testify/assert"
)

func TestPMs_GetPM_CorrectData_AllCases(t *testing.T) {
	// prepare
	pms := buildPMS()
	// act
	t.Run("exists GET /", func(t *testing.T) {
		// assert
		assert.NotNil(t, pms.GetPathMatcher(http.MethodGet, "/"))
	})
	t.Run("not exists GET /123", func(t *testing.T) {
		// assert
		assert.Nil(t, pms.GetPathMatcher(http.MethodGet, "/123"))
	})
	t.Run("exists POST /", func(t *testing.T) {
		// assert
		assert.NotNil(t, pms.GetPathMatcher(http.MethodPost, "/"))
	})
	t.Run("not exists POST /123", func(t *testing.T) {
		// assert
		assert.Nil(t, pms.GetPathMatcher(http.MethodPost, "/123"))
	})
	t.Run("not exists empty method", func(t *testing.T) {
		assert.Nil(t, pms.GetPathMatcher(http.MethodDelete, "/"))
	})
}

func TestPMs_Match_CorrectData_AllCases(t *testing.T) {
	// prepare
	pms := buildPMS()
	// act
	t.Run("exists GET /", func(t *testing.T) {
		// assert
		assert.True(t, pms.Match(http.MethodGet, "/"))
	})
	//t.Run("not exists GET /123", func(t *testing.T) {
	//	// assert
	//	assert.False(t, pms.Match(http.MethodGet, "/123"))
	//})
	t.Run("exists POST /", func(t *testing.T) {
		assert.True(t, pms.Match(http.MethodPost, "/"))
	})
	t.Run("not exists POST /123", func(t *testing.T) {
		assert.False(t, pms.Match(http.MethodPost, "/123"))
	})
}

func buildPMS() *http2.PathMatchers {
	pm1 := http2.NewPathMatcher(http.MethodGet, "/", `^/[^/]*$`)
	pm2 := http2.NewPathMatcher(http.MethodPost, "/", `/$`)
	return http2.NewPathMatchers(pm1, pm2)
}
