package tunnel

import (
	"math/rand"
	"time"
)

func NextBackoff(prev time.Duration) time.Duration {
	if prev <= 0 {
		prev = time.Second
	} else {
		prev *= 2
	}
	max := 30 * time.Second
	if prev > max {
		prev = max
	}
	j := time.Duration(rand.Int63n(int64(prev / 5 + 1)))
	return prev + j
}

func SuggestFreePort(bind string, preferred int) int {
	if preferred <= 0 {
		preferred = 10000
	}
	if bind == "" {
		bind = "127.0.0.1"
	}
	if available(bind, preferred) {
		return preferred
	}
	for p := preferred + 1; p < preferred+500 && p < 65535; p++ {
		if available(bind, p) {
			return p
		}
	}
	for p := 10000; p < 20000; p++ {
		if available(bind, p) {
			return p
		}
	}
	return 0
}
