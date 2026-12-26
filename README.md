# HTTP
[![Go Reference](https://pkg.go.dev/badge/github.com/metacubex/http.svg)](https://pkg.go.dev/github.com/metacubex/http)

backport net/http for go1.20+

export `net/http` from:
https://github.com/golang/go/tree/adec0c0186b6e1afce883d96c91a82a1b8e61678/src/net/http

export `golang.org/x/net/http2` from:
https://github.com/golang/net/tree/65c284c7f939c05cc59a39ffb1ce2d420c74c273/http2

export `golang.org/x/net/http/httpguts` and `golang.org/x/net/http/httpproxy` from:
https://github.com/golang/net/tree/65c284c7f939c05cc59a39ffb1ce2d420c74c273/http

export `golang.org/x/net/publicsuffix` from:
https://github.com/golang/net/tree/65c284c7f939c05cc59a39ffb1ce2d420c74c273/publicsuffix

special modify:
- add TLSConn interface and not depend on *tls.Conn type
    ```Go
    type TLSConn interface {
        net.Conn
        NetConn() net.Conn
        HandshakeContext(ctx context.Context) error
        ConnectionState() tls.ConnectionState
    }
    ```
- add CloseAllConnections interface to close all pooled HTTP/1 and HTTP/2 connections
    ```Go
    type CloseAllConnections interface {
        CloseAllConnections()
    }
    ```
- net/http: fix NewClientConn not fully respected the passed-in context | https://go-review.googlesource.com/c/go/+/775408
- net/http/internal/http2: support non-tls.Conn TLS conn in forceCloseConn | https://go-review.googlesource.com/c/go/+/775409
- net/http: fix Server's UnencryptedHTTP2 does not work TLS without ALPN | https://go-review.googlesource.com/c/go/+/775734
- net/http: fix Transport's UnencryptedHTTP2 does not work TLS without ALPN | https://go-review.googlesource.com/c/go/+/776240
- prevent HTTP/2 read loops from mistaking an underlying reader's StreamError for a stream error parsed on the current connection | https://github.com/golang/go/issues/80567
- set a deadline for HTTP/1 background reads on wrapped connections
- clear read and write deadlines separately on Hijack
- fix HTTP/1 background reads treating wrapped timeouts as connection errors
