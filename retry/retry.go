// Package retry runs a function until it succeeds or attempts run out.
package retry

import (
	"math/rand"
	"time"
)

// Do calls fn up to attempts times, sleeping base*2^i between tries.
func Do(attempts int, base time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		d := base << i
		time.Sleep(d/2 + time.Duration(rand.Int63n(int64(d/2)+1)))
	}
	return err
}
