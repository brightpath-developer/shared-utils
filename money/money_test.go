package money

import "testing"

func TestRound(t *testing.T) {
	if Round(19.995) != 2000 {
		t.Fatal(Round(19.995))
	}
}
