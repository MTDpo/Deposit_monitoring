package htmlutil

import "testing"

func TestParsePercent(t *testing.T) {
	t.Parallel()
	v, ok := ParsePercent("16,5%")
	if !ok || v != 16.5 {
		t.Fatalf("got %v %v", v, ok)
	}
}

func TestParseTermRange(t *testing.T) {
	t.Parallel()
	a, b := ParseTermRange("91–370 дней")
	if a == nil || b == nil || *a != 91 || *b != 370 {
		t.Fatalf("got %v %v", a, b)
	}
}
