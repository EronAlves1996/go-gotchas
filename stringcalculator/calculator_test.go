package stringcalculator

import "testing"

func TestZeroedString(t *testing.T) {
	n, err := Add("")
	if err != nil {
		t.Fatalf("Should not produce errors")
	}

	if n != 0 {
		t.Fatalf("Want %d, found %d", 0, n)
	}
}
