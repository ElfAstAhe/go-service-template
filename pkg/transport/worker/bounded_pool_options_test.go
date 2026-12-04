package worker

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewBasePoolOptions_Defaults(t *testing.T) {
	opts := NewBoundedPoolOptions[string]()

	assert.Equal(t, DefaultBoundedPoolWorkerCount, opts.WorkerCount)
	assert.Equal(t, DefaultBoundedPoolDataCapacity, opts.DataCapacity)
	assert.Equal(t, DefaultBoundedPoolCompleteProcess, opts.CompleteProcess)
	assert.Equal(t, DefaultBoundedPoolStopTimeout, opts.StopTimeout)
	assert.Empty(t, opts.Name)
	assert.Nil(t, opts.JobHandler)
}

func TestBasePoolOptions_FluentAPI(t *testing.T) {
	var jobHandler PoolJobHandler[string] = func(ctx context.Context, workerIndex int, data string) error { return nil }

	opts := NewBoundedPoolOptions[string]()

	WithBoundedPoolName[string]("custom-pool")(opts)
	WithBoundedPoolWorkerCount[string](10)(opts)
	WithBoundedPoolDataCapacity[string](128)(opts)
	WithPoolCompleteProcess[string](false)(opts)
	WithBoundedPoolStopTimeout[string](time.Second * 10)(opts)
	WithBoundedPoolJobHandler[string](jobHandler)(opts)

	assert.Equal(t, "custom-pool", opts.Name)
	assert.Equal(t, 10, opts.WorkerCount)
	assert.Equal(t, 128, opts.DataCapacity)
	assert.False(t, opts.CompleteProcess)
	assert.Equal(t, time.Second*10, opts.StopTimeout)
	assert.NotNil(t, opts.JobHandler)
}

func TestBasePoolOptions_Validate(t *testing.T) {
	var validHandler PoolJobHandler[string] = func(ctx context.Context, workerIndex int, data string) error { return nil }

	tests := []struct {
		name    string
		modify  func(*testing.T, *BoundedPoolOptions[string])
		wantErr bool
	}{
		{
			name: "valid options",
			modify: func(t *testing.T, o *BoundedPoolOptions[string]) {
				o.Name = "valid-pool"
				o.JobHandler = validHandler
			},
			wantErr: false,
		},
		{
			name: "empty name",
			modify: func(t *testing.T, o *BoundedPoolOptions[string]) {
				o.Name = "   "
				o.JobHandler = validHandler
			},
			wantErr: true,
		},
		{
			name: "invalid worker count",
			modify: func(t *testing.T, o *BoundedPoolOptions[string]) {
				o.Name = "valid-pool"
				o.WorkerCount = 0
				o.JobHandler = validHandler
			},
			wantErr: true,
		},
		{
			name: "invalid data capacity",
			modify: func(t *testing.T, o *BoundedPoolOptions[string]) {
				o.Name = "valid-pool"
				o.DataCapacity = -5
				o.JobHandler = validHandler
			},
			wantErr: true,
		},
		{
			name: "invalid stop timeout",
			modify: func(t *testing.T, o *BoundedPoolOptions[string]) {
				o.Name = "valid-pool"
				o.StopTimeout = 0
				o.JobHandler = validHandler
			},
			wantErr: true,
		},
		{
			name: "nil job handler",
			modify: func(t *testing.T, o *BoundedPoolOptions[string]) {
				o.Name = "valid-pool"
				o.JobHandler = nil
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := NewBoundedPoolOptions[string]()
			tt.modify(t, opts)
			err := opts.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
