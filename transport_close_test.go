package http_test

import (
	"context"
	"errors"
	"io"
	"net"
	stdhttp "net/http"
	stdtest "net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/http/http2"
	"github.com/metacubex/http/httptest"
	"github.com/metacubex/tls"
)

func TestCloseAllConnectionsNewClientConn(t *testing.T) {
	runSynctest(t, func(t *testing.T, mode testMode) {
		cst := newClientServerTest(t, mode, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		cc, err := cst.tr.NewClientConn(context.Background(), mode.Scheme(), "example.tld:1234")
		if err != nil {
			t.Fatal(err)
		}
		defer cc.Close()

		cst.tr.CloseAllConnections()
		req, err := http.NewRequest("GET", cst.ts.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := cc.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	})
}

func TestCloseAllConnections(t *testing.T) {
	http.CondSkipHTTP2(t)
	// Both transports share the same HTTP/1 and HTTP/2 connections.
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		MaxConnsPerHost: 1,
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Remote-Addr", r.RemoteAddr)
		if r.URL.Path == "/active" {
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}
	})
	// Link both HTTP packages to catch collisions with standard-library symbols.
	var interrupted atomic.Bool
	h1 := stdtest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Header().Set("Remote-Addr", r.RemoteAddr)
		switch r.URL.Path {
		case "/active":
			w.(stdhttp.Flusher).Flush()
			<-r.Context().Done()
		case "/interrupt":
			if interrupted.Swap(true) {
				t.Error("retried interrupted HTTP/1 request")
				return
			}
			tr.CloseAllConnections()
		}
	}))
	defer h1.Close()
	h2 := httptest.NewUnstartedServer(h)
	h2.EnableHTTP2 = true
	// A busy connection at the stream limit is absent from the available list.
	h2.Config.HTTP2 = &http.HTTP2Config{MaxConcurrentStreams: 1}
	h2.StartTLS()
	defer h2.Close()
	tr2, err := http2.ConfigureTransports(tr)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	addr := func(url string, proto int) string {
		t.Helper()
		res, err := client.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if _, err := io.Copy(io.Discard, res.Body); err != nil {
			t.Fatal(err)
		}
		if res.ProtoMajor != proto {
			t.Fatalf("got %s, want HTTP/%d", res.Proto, proto)
		}
		return res.Header.Get("Remote-Addr")
	}
	// A connection passed directly to the HTTP/2 wrapper belongs to the caller.
	nc, err := tls.Dial("tcp", h2.Listener.Addr().String(), &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{"h2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	cc, err := tr2.NewClientConn(nc)
	if err != nil {
		nc.Close()
		t.Fatal(err)
	}
	defer cc.Close()

	a, b := addr(h1.URL, 1), addr(h2.URL, 2)
	tr2.CloseAllConnections()
	if addr(h2.URL, 2) == b {
		t.Fatal("reused idle HTTP/2 connection after close")
	}
	if addr(h1.URL, 1) == a {
		t.Fatal("reused idle HTTP/1 connection after close")
	}
	active := func(url string) *http.Response {
		t.Helper()
		res, err := client.Get(url + "/active")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { res.Body.Close() })
		return res
	}
	r1, r2 := active(h1.URL), active(h2.URL)
	tr.CloseAllConnections()
	checkInterrupted := func(url string, res *http.Response) {
		t.Helper()
		if _, err := io.ReadAll(res.Body); err == nil || errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s active request was not interrupted: %v", res.Proto, err)
		}
		if addr(url, res.ProtoMajor) == res.Header.Get("Remote-Addr") {
			t.Errorf("reused closed %s connection", res.Proto)
		}
	}
	checkInterrupted(h1.URL, r1)
	checkInterrupted(h2.URL, r2)

	// Reuse the idle HTTP/1 connection for an exclusive request and interrupt
	// it before the response headers arrive. It must not be retried.
	req, err := http.NewRequest("GET", h1.URL+"/interrupt", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Close = true
	if res, err := client.Do(req); err == nil {
		res.Body.Close()
		t.Fatal("exclusive HTTP/1 request was not interrupted")
	} else if !errors.Is(err, net.ErrClosed) {
		t.Fatalf("interrupted HTTP/1 request: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := cc.Ping(ctx); err != nil {
		t.Fatalf("HTTP/2 NewClientConn was closed: %v", err)
	}
}
