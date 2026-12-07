package auth

import (
	"testing"

	"github.com/ElfAstAhe/go-service-template/pkg/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultAuthBasicConfig(t *testing.T) {
	cfg := NewDefaultBasicConfig()

	require.NotNil(t, cfg)
	assert.Equal(t, DefaultBasicEnabled, cfg.Enabled)
	assert.Equal(t, DefaultBasicRealm, cfg.Realm)
}

func TestAuthBasicConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		cfg       *BasicConfig
		expectErr bool
	}{
		{
			name: "success - disabled config skips validation",
			cfg: &BasicConfig{
				Enabled: false,
			},
			expectErr: false,
		},
		{
			name: "success - valid enabled config",
			cfg: NewBasicConfig(
				true,
				"Admin Area",
			),
			expectErr: false,
		},
		{
			name: "failed - empty realm",
			cfg: NewBasicConfig(
				true,
				"   ",
			),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()

			if tt.expectErr {
				var cfgErr *errs.ConfigValidateError
				require.Error(t, err)
				assert.ErrorAs(t, err, &cfgErr)
				return
			}

			require.NoError(t, err)
		})
	}
}
