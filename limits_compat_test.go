//go:build !go1.28

package http_test

import (
	"strings"
	"testing"

	"github.com/metacubex/http"
)

func TestBackportQueryLimits(t *testing.T) {
	t.Setenv("GODEBUG", "urlmaxqueryparams=1")
	r, err := http.NewRequest("GET", "http://example.org/?k=a&k=b", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ParseQuery(); err == nil || len(r.Query) != 0 {
		t.Fatalf("default limit: query %v, error %v", r.Query, err)
	}
	r.Query = nil
	if err := r.ParseQueryWithLimits(http.QueryLimits{MaxValueCount: 2}); err != nil || len(r.Query["k"]) != 2 {
		t.Fatalf("explicit limit: query %v, error %v", r.Query, err)
	}
}
