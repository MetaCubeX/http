package synctest

import (
	"context"
	"testing"
)

// Context uses the bubble-associated context where available.
func Context(t testing.TB) context.Context {
	if tc, ok := t.(interface{ Context() context.Context }); ok {
		return tc.Context()
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx
}
