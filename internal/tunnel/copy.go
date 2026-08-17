package tunnel

import (
	"io"
	"net"
	"sync/atomic"
)

func pipe(a, b net.Conn) {
	defer a.Close()
	defer b.Close()
	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(a, b)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(b, a)
		done <- struct{}{}
	}()
	<-done
}

func pipeCount(a, b net.Conn, in, out *atomic.Int64) {
	defer a.Close()
	defer b.Close()
	done := make(chan struct{}, 2)
	go func() {
		n, _ := io.Copy(a, b)
		if out != nil {
			out.Add(n)
		}
		done <- struct{}{}
	}()
	go func() {
		n, _ := io.Copy(b, a)
		if in != nil {
			in.Add(n)
		}
		done <- struct{}{}
	}()
	<-done
}
