// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package http2

import "github.com/metacubex/http"

const CoalescedDialRetryTimeout = coalescedDialRetryTimeout

func (t *Transport) TestTransport() *http.Transport {
	return t.init()
}

func (s *Server) TestSetNewConnFunc(f func(*ServerConn)) {
	panic("ServerConns are only available with http2legacy")
}
