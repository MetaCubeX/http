package http

import (
	"context"
	"net"

	"github.com/metacubex/tls"
)

// TLSConn is a TLS connection usable by TLSNextProto callbacks.
type TLSConn interface {
	net.Conn
	NetConn() net.Conn
	HandshakeContext(ctx context.Context) error
	ConnectionState() tls.ConnectionState
}

var _ TLSConn = (*tls.Conn)(nil)
