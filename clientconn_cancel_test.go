//go:build !nethttpomithttp2 && !nethttpomithttp2client

package http_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/metacubex/http"
)

func TestNewClientConnCancelDuringHTTP2Preface(t *testing.T) {
	client, peer := net.Pipe()
	defer client.Close()
	defer peer.Close()
	tr := &http.Transport{
		Protocols:   new(http.Protocols),
		DialContext: func(context.Context, string, string) (net.Conn, error) { return client, nil },
	}
	tr.Protocols.SetUnencryptedHTTP2(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := tr.NewClientConn(ctx, "http", "example.org:80")
		result <- err
	}()
	// Read only the first byte, leaving the preface write blocked.
	peer.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := peer.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("NewClientConn returned %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("NewClientConn blocked after cancellation")
	}
}
