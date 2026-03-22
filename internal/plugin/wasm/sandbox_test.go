package wasm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/plugin/wasm"
)

// minimalWASM returns a minimal valid WASM module binary that exports a _start function.
// This is a WAT (WebAssembly Text) compiled to bytes:
//
//	(module
//	  (func (export "_start"))
//	)
//
// The magic bytes are: 0x00 0x61 0x73 0x6D (WASM magic) + 0x01 0x00 0x00 0x00 (version 1)
func minimalWASM() []byte {
	// Minimal WASM module with _start export, no-op function body.
	// Generated from: (module (func (export "_start")))
	return []byte{
		0x00, 0x61, 0x73, 0x6D, // magic
		0x01, 0x00, 0x00, 0x00, // version
		// type section: one function type () -> ()
		0x01, 0x05, 0x01, 0x60, 0x00, 0x00,
		// function section: one function of type 0
		0x03, 0x02, 0x01, 0x00,
		// export section: "_start" -> func 0
		0x07, 0x0A, 0x01, 0x06, 0x5F, 0x73, 0x74, 0x61, 0x72, 0x74, 0x00, 0x00,
		// code section: one function, empty body
		0x0A, 0x04, 0x01, 0x02, 0x00, 0x0B,
	}
}

func TestSandbox_Execute(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		wasm      []byte
		input     []byte
		wantErr   bool
		errTarget error
	}{
		{
			name:    "invalid WASM bytes rejected",
			wasm:    []byte("not a wasm module"),
			input:   nil,
			wantErr: true,
		},
		{
			name:    "empty bytes rejected",
			wasm:    []byte{},
			input:   nil,
			wantErr: true,
		},
		{
			name:    "valid minimal WASM executes successfully",
			wasm:    minimalWASM(),
			input:   nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			caps := wasm.NewCapabilitySet(nil)
			sb, err := wasm.NewSandbox(ctx, caps, 1_000_000)
			require.NoError(t, err)
			defer sb.Close(ctx) //nolint:errcheck

			_, err = sb.Execute(ctx, tt.wasm, tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errTarget != nil {
					assert.True(t, errors.Is(err, tt.errTarget))
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSandbox_FuelExhausted(t *testing.T) {
	t.Parallel()

	// Build a WASM module with an infinite loop.
	// WAT: (module (func (export "_start") (loop $l br $l)))
	infiniteLoopWASM := []byte{
		0x00, 0x61, 0x73, 0x6D, // magic
		0x01, 0x00, 0x00, 0x00, // version
		// type section: () -> ()
		0x01, 0x05, 0x01, 0x60, 0x00, 0x00,
		// function section
		0x03, 0x02, 0x01, 0x00,
		// export section: "_start" -> func 0
		0x07, 0x0A, 0x01, 0x06, 0x5F, 0x73, 0x74, 0x61, 0x72, 0x74, 0x00, 0x00,
		// code section: loop + br 0
		0x0A, 0x08, 0x01, 0x06, 0x00,
		0x03, 0x40, // loop block type void
		0x0C, 0x00, // br 0 (back to loop top)
		0x0B, // end loop
		0x0B, // end func
	}

	ctx := context.Background()
	caps := wasm.NewCapabilitySet(nil)
	// Very low fuel limit to trigger termination quickly.
	sb, err := wasm.NewSandbox(ctx, caps, 1000)
	require.NoError(t, err)
	defer sb.Close(ctx) //nolint:errcheck

	_, err = sb.Execute(ctx, infiniteLoopWASM, nil)
	require.Error(t, err)
	assert.True(t, errors.Is(err, wasm.ErrFuelExhausted), "expected ErrFuelExhausted, got: %v", err)
}

func TestSandbox_Close(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	caps := wasm.NewCapabilitySet(nil)
	sb, err := wasm.NewSandbox(ctx, caps, 1_000_000)
	require.NoError(t, err)
	err = sb.Close(ctx)
	assert.NoError(t, err)
}
