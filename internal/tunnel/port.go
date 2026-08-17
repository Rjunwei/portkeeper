package tunnel

import (
	"fmt"
	"net"
)

func available(bind string, port int) bool {
	ln, err := net.Listen("tcp", net.JoinHostPort(bind, fmt.Sprintf("%d", port)))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func PortInUse(bind string, port int) bool {
	return !available(bind, port)
}
