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

func TestBackportMultipartLimits(t *testing.T) {
	const body = "--b\r\nContent-Disposition: form-data; name=\"key\"\r\n\r\nvalue\r\n--b--\r\n"
	for _, n := range []int{-1, 0, 1} {
		r, err := http.NewRequest("POST", "http://example.org/", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", "multipart/form-data; boundary=b")
		limits := http.MultipartFormLimits{
			MaxMemory:           int64(n),
			MaxFileMemory:       1,
			MaxFileDisk:         int64(n),
			MaxPartCount:        n,
			MaxHeaderValueCount: n,
		}
		if err := r.ParseMultipartFormWithLimits(limits); err != nil {
			t.Errorf("%+v: %v", limits, err)
		} else if r.Form.Get("key") != "value" {
			t.Errorf("%+v: form = %v", limits, r.Form)
		}
	}
}
