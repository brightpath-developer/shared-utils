package money

import "testing"

func TestRound(t *testing.T) {
	if Round(19.995) != 2000 {
		t.Fatal(Round(19.995))
	}
}

func TestFormat(t *testing.T) {
	if Format(1999) != "$19.99" {
		t.Fatal(Format(1999))
	}
}
