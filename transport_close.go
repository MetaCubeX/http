package http

import "net"

// CloseAllConnections is implemented by transports that can close both
// active and idle connections in their connection pool.
type CloseAllConnections interface {
	CloseAllConnections()
}

// CloseAllConnections closes all pooled HTTP/1 and HTTP/2 connections,
// interrupting in-flight requests. Connections created by
// [Transport.NewClientConn] remain under the caller's control.
func (t *Transport) CloseAllConnections() {
	t.nextProtoOnce.Do(t.onceSetNextProtoDefaults)

	t.poolCloseAllConnections()

	// Tell associated transports to close their connections.

	// Probably an older x/net/http2 transport registered via Transport.RegisterProtocol.
	// Modern x/net/http2 wraps this Transport and shares its connection pool.
	if t2, ok := t.closeIdleFunc.(CloseAllConnections); ok {
		t2.CloseAllConnections()
	}
}

// poolCloseAllConnections closes active and idle connections in the pool.
func (t *Transport) poolCloseAllConnections() {
	var toClose map[*poolConn]struct{}
	t.withPoolLock(func() {
		t.pool.closeIdle = true
		// Detach the set so the state changes below won't remove
		// connections from toClose. The set already includes alt conns.
		toClose, t.pool.conns = t.pool.conns, nil
		for _, ent := range t.pool.ents {
			// Cancel dials in progress where the initiating request
			// is no longer waiting.
			for it := ent.dials.all(); it.next != nil; {
				dial := it.take()
				if !ent.waiters.contains(dial) {
					dial.dialCancel()
				}
			}
		}
		for pconn := range toClose {
			pconn.closing = true
			t.poolConnStateChangedLocked(pconn)
		}
	})
	for pconn := range toClose {
		if pc, ok := pconn.cc.(*persistConn); ok {
			// Don't retry an interrupted request on a reused HTTP/1 connection.
			pc.cancelRequest(net.ErrClosed)
		} else {
			pconn.cc.Close()
		}
	}
}

// trackConnLocked follows pool membership, ignoring changes between idle,
// active and exclusive states. NewClientConn connections never enter the pool.
func (p *clientConnPool) trackConnLocked(c *poolConn, wasPooled, pooled bool) {
	if wasPooled == pooled {
		return
	}
	if !pooled {
		delete(p.conns, c)
		return
	}
	if p.conns == nil {
		p.conns = make(map[*poolConn]struct{})
	}
	p.conns[c] = struct{}{}
}
