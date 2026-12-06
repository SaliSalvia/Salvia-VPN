package proxy

import (
	"io"
	"testing"
)

// benchmarkTunnelWriteBuffer measures the ring buffer's hand-off: one
// writer of chunk-sized writes, as copyConn's 64 KiB loop writes into the
// tunnel, against one reader draining it, as the HTTP transport does.
// Every write that crosses a wraparound or a notEmpty/notFull wait takes
// the same path a tunnel's upload traffic does.
func benchmarkTunnelWriteBuffer(b *testing.B, chunk, readSize int) {
	b.SetBytes(int64(chunk))
	buf := newTunnelWriteBuffer(defaultTunnelWriteBufSize)
	payload := make([]byte, chunk)
	scratch := make([]byte, readSize)

	readDone := make(chan error, 1)
	go func() {
		var err error
		left := int64(b.N) * int64(chunk)
		for left > 0 {
			n, rerr := buf.Read(scratch)
			left -= int64(n)
			if rerr != nil && rerr != io.EOF && err == nil {
				err = rerr
			}
		}
		readDone <- err
	}()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := buf.Write(payload); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()

	buf.Close()
	if err := <-readDone; err != nil {
		b.Fatal(err)
	}
}

// BenchmarkTunnelWriteBuffer64K is one tunnel's steady state: 64 KiB
// writes, the copy loop's whole buffer at a time, against a 64 KiB ring.
func BenchmarkTunnelWriteBuffer64K(b *testing.B) {
	benchmarkTunnelWriteBuffer(b, 64<<10, 64<<10)
}

// BenchmarkTunnelWriteBuffer16K is a slower reader's case: 16 KiB reads
// keep the writer waiting on notFull, the hand-off that bounds upload
// throughput on every tunnel.
func BenchmarkTunnelWriteBuffer16K(b *testing.B) {
	benchmarkTunnelWriteBuffer(b, 64<<10, 16<<10)
}

// BenchmarkTunnelWriteBufferSmall is a chatty connection's case: 4 KiB
// writes, a WebSocket or a DNS-over-HTTPS stream, through the same ring.
func BenchmarkTunnelWriteBufferSmall(b *testing.B) {
	benchmarkTunnelWriteBuffer(b, 4<<10, 4<<10)
}
