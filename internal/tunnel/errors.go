package tunnel

import (
	"errors"
	"strings"
)

const (
	CodeNetworkTimeout   = "network_timeout"
	CodeEOF              = "eof"
	CodeKeepaliveTimeout = "keepalive_timeout"
	CodeSleepWake        = "sleep_wake"
	CodeAuthFailed       = "auth_failed"
	CodeHostKeyChanged   = "hostkey_changed"
	CodeHostKeyUnknown   = "hostkey_unknown"
	CodePortInUse        = "port_in_use"
	CodeRemoteUnreach    = "remote_unreachable"
	CodeListenFailed     = "listen_failed"
	CodePermission       = "permission"
)

func Classify(err error) string {
	if err == nil {
		return ""
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "auth_failed"), strings.Contains(s, "unable to authenticate"), strings.Contains(s, "permission denied"):
		return CodeAuthFailed
	case strings.Contains(s, "hostkey_changed"):
		return CodeHostKeyChanged
	case strings.Contains(s, "hostkey_unknown"):
		return CodeHostKeyUnknown
	case strings.Contains(s, "address already in use"), strings.Contains(s, "only one usage of each socket address"):
		return CodePortInUse
	case strings.Contains(s, "i/o timeout"), strings.Contains(s, "timeout"):
		return CodeNetworkTimeout
	case strings.Contains(s, "eof"), strings.Contains(s, "connection reset"):
		return CodeEOF
	case strings.Contains(s, "keepalive"):
		return CodeKeepaliveTimeout
	case strings.Contains(s, "permission"):
		return CodePermission
	default:
		return CodeEOF
	}
}

func Retryable(code string) bool {
	switch code {
	case CodeNetworkTimeout, CodeEOF, CodeKeepaliveTimeout, CodeSleepWake:
		return true
	default:
		return false
	}
}

func IsAuthOrHostKey(err error) bool {
	c := Classify(err)
	return c == CodeAuthFailed || c == CodeHostKeyChanged || c == CodeHostKeyUnknown
}

var ErrStopped = errors.New("stopped")
