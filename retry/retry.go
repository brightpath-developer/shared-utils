// Package retry runs a function until it succeeds or attempts run out.
package retry

import "time"

// Do calls fn (never, if attempts is 0) up to attempts times, sleeping base*2^i between tries.
func Do(attempts int, base time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		time.Sleep(base << i)
	}
	return err
}
