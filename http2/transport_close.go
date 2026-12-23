package http2

import "github.com/metacubex/http"

// CloseAllConnections is the connection closer interface shared with http.
type CloseAllConnections = http.CloseAllConnections

// CloseAllConnections closes active and idle connections in the shared
// transport pool. It leaves connections created by NewClientConn open.
func (t *Transport) CloseAllConnections() {
	t1 := t.init()
	t1.CloseAllConnections()
}
