// Package money rounds and formats amounts in cents.
package money

import (
	"fmt"
	"math"
)

// Round converts dollars to whole cents, half away from zero.
func Round(dollars float64) int64 {
	return int64(math.Round(dollars * 100))
}

// Format prints cents as dollars.
func Format(cents int64) string {
	if cents < 0 {
		return "-" + Format(-cents)
	}
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}
