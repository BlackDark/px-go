package proxy

import (
	"io"
	"net"
	"sync"
	"time"
)

const relayBufferSize = 32 * 1024

type closeWriter interface {
	CloseWrite() error
}

// closeWrite half-closes the write side so the peer can still deliver the
// response after we stop reading. Plain Close would drop it. Silently no-ops
// for conns that do not implement CloseWrite; real TCP conns and bufferedConn
// wrappers do, and the idle deadline still bounds the wait.
func closeWrite(c net.Conn) {
	if cw, ok := c.(closeWriter); ok {
		_ = cw.CloseWrite()
	}
}

func Relay(left, right net.Conn, idle time.Duration) {
	var wg sync.WaitGroup
	pump := func(dst, src net.Conn) {
		defer wg.Done()
		buf := make([]byte, relayBufferSize)
		for {
			_ = src.SetReadDeadline(time.Now().Add(idle))
			n, err := src.Read(buf)
			if n > 0 {
				_ = dst.SetWriteDeadline(time.Now().Add(idle))
				if _, werr := dst.Write(buf[:n]); werr != nil {
					// Deliberately not closing src here: in the client->upstream
					// direction src is the client, and a failed write there means
					// upstream is already gone or half-closed while its response may
					// still be readable. Closing it would discard that response; the
					// opposite pump is expected to finish delivering it, bounded by
					// its own idle deadline.
					break
				}
			}
			if err != nil {
				if err != io.EOF {
					_ = src.Close()
				}
				break
			}
		}
		closeWrite(dst)
	}
	wg.Add(2)
	go pump(left, right)
	go pump(right, left)
	wg.Wait()
	_ = left.Close()
	_ = right.Close()
}
