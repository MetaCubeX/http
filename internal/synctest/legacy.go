//go:build !go1.25

package synctest

import (
	"testing"
	"time"
)

// Only use real time for tests that don't require a fake clock or Wait.
func Run(t *testing.T, f func(*testing.T)) {
	t.Helper()
	f(t)
}

func RunSubtest(t *testing.T, name string, f func(*testing.T)) {
	t.Helper()
	t.Run(name, f)
}

// Fake time and goroutine quiescence cannot be emulated with real sleeps.
// Skip those cases at their entry point, before starting any goroutines.
func Test(t *testing.T, f func(*testing.T)) {
	t.Helper()
	t.Skip("requires testing/synctest (Go 1.25)")
}

func Subtest(t *testing.T, name string, f func(*testing.T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) { Test(t, f) })
}

// Fail if a test accidentally uses bubble primitives outside Test.
func Wait()               { panic("synctest.Wait outside synctest.Test") }
func Sleep(time.Duration) { panic("synctest.Sleep outside synctest.Test") }
