package http

import (
	"context"
	"strings"
	"testing"
)

// The main module can select compatibility defaults even with GODEBUG unset.
// These checks cover the HTTP settings changed since Go 1.20.
func TestGo128HTTPDefaults(t *testing.T) {
	t.Setenv("GODEBUG", "")
	if !cookieNumWithinMax(3000) || cookieNumWithinMax(3001) {
		t.Error("want a 3000-cookie limit")
	}
	if n := maxContentRanges(); n != 200 {
		t.Errorf("got %d ranges, want 200", n)
	}
	if _, _, err := parseContentLength([]string{""}); err == nil {
		t.Error("accepted an empty Content-Length")
	}
	if httpservecontentkeepheaders.Value() == "1" {
		t.Error("ServeContent keeps headers on error")
	}
	mux := NewServeMux()
	mux.HandleFunc("GET /{id}", func(ResponseWriter, *Request) {})
	req, err := NewRequest("GET", "http://example.org/test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, pat := mux.Handler(req); pat != "GET /{id}" {
		t.Errorf("got pattern %q, want Go 1.22+ routing", pat)
	}
	tr := new(Transport)
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	tr.prepareTransportCancel(req, cancel)
	tr.CancelRequest(req)
	if ctx.Err() != nil {
		t.Error("CancelRequest canceled a request by default")
	}
	t.Setenv("GODEBUG", "httptransportcancelrequest=1")
	tr.CancelRequest(req)
	if ctx.Err() == nil {
		t.Error("explicit CancelRequest override ignored")
	}
}

func TestGo128HTTP2Defaults(t *testing.T) {
	for _, test := range []struct {
		env            string
		client, server bool
	}{
		{"", true, true},
		{"http2client=0", false, true},
		{"http2server=0", true, false},
		{"http2client=0,http2client=1", true, true},
	} {
		t.Setenv("GODEBUG", test.env)
		if got := new(Transport).protocols().HTTP2(); got != test.client {
			t.Errorf("GODEBUG=%q: client HTTP/2 = %t, want %t", test.env, got, test.client)
		}
		if got := new(Server).protocols().HTTP2(); got != test.server {
			t.Errorf("GODEBUG=%q: server HTTP/2 = %t, want %t", test.env, got, test.server)
		}
	}
}

func TestGo128QueryDefaults(t *testing.T) {
	for _, test := range []struct {
		env     string
		count   int
		wantErr bool
	}{
		{"", 10000, false},
		{"", 10001, true},
		{"urlmaxqueryparams=0", 10001, false},
		{"urlmaxqueryparams=0,urlmaxqueryparams=1", 2, true},
		{"urlmaxqueryparams=1,urlmaxqueryparams=", 2, false},
	} {
		t.Setenv("GODEBUG", test.env)
		values := strings.Repeat("a=b&", test.count-1) + "a=b"
		r, err := NewRequest("POST", "http://example.org/?"+values, strings.NewReader(values))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if err := r.ParseQuery(); (err != nil) != test.wantErr {
			t.Errorf("GODEBUG=%q, %d query values: got %v, want error %v", test.env, test.count, err, test.wantErr)
		}
		if err := r.ParsePostForm(); (err != nil) != test.wantErr {
			t.Errorf("GODEBUG=%q, %d form values: got %v, want error %v", test.env, test.count, err, test.wantErr)
		}
	}
}
