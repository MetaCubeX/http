//go:build !nethttpomithttp2 && !nethttpomithttp2client && !nethttpomithttp2server

package http_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/metacubex/http"
	"github.com/metacubex/http/httptest"
	"github.com/metacubex/tls"
)

type wrappedTLSConn struct{ *tls.Conn }

var _ http.TLSConn = wrappedTLSConn{}

func TestHTTP2TLSWithoutALPN(t *testing.T) {
	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.TLS.NegotiatedProtocol != "" || r.ProtoMajor != 2 {
			t.Errorf("unexpected server protocol %q or TLS state %+v", r.Proto, r.TLS)
		}
	}))
	srv.Config.Protocols = protocols
	srv.TLS = &tls.Config{NextProtos: []string{}}
	srv.StartTLS()
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 5 * time.Second
	tr := client.Transport.(*http.Transport)
	tr.Protocols = protocols
	tr.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := new(net.Dialer).DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		conf := tr.TLSClientConfig.Clone()
		conf.ServerName, _, _ = net.SplitHostPort(addr)
		return wrappedTLSConn{tls.Client(c, conf)}, nil
	}
	res, err := client.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.TLS == nil || res.TLS.NegotiatedProtocol != "" || res.ProtoMajor != 2 {
		t.Fatalf("unexpected client protocol %q or TLS state %+v", res.Proto, res.TLS)
	}
}
