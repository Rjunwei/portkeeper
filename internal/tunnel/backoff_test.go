package tunnel

import (
	"testing"
	"time"
)

func TestNextBackoff(t *testing.T) {
	d := time.Duration(0)
	for i := 0; i < 8; i++ {
		n := NextBackoff(d)
		if n < d && d < 30*time.Second {
			t.Fatalf("backoff decreased: %s -> %s", d, n)
		}
		if n > 36*time.Second {
			t.Fatalf("backoff too large: %s", n)
		}
		d = n
	}
}

func TestSuggestFreePort(t *testing.T) {
	p := SuggestFreePort("127.0.0.1", 18080)
	if p <= 0 {
		t.Fatal("no free port")
	}
}

func TestClassify(t *testing.T) {
	if Classify(errStr("unable to authenticate")) != CodeAuthFailed {
		t.Fatal("auth")
	}
	if Classify(errStr("i/o timeout")) != CodeNetworkTimeout {
		t.Fatal("timeout")
	}
	if !Retryable(CodeEOF) || Retryable(CodeAuthFailed) {
		t.Fatal("retryable")
	}
}

type errStr string

func (e errStr) Error() string { return string(e) }
