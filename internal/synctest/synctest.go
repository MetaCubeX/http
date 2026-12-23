//go:build go1.25

// Package synctest supplies the Go 1.28 test helpers on Go 1.25 and later.
package synctest

import (
	"testing"
	"testing/synctest"
	"time"
)

var Test = synctest.Test
var Wait = synctest.Wait

// Run and RunSubtest use real time only on toolchains without testing/synctest.
var Run = Test
var RunSubtest = Subtest

// Subtest and Sleep are the exact equivalents documented by testing/synctest.
func Subtest(t *testing.T, name string, f func(*testing.T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
		Test(t, f)
	})
}

func Sleep(d time.Duration) {
	time.Sleep(d)
	Wait()
}
