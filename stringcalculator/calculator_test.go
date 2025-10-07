package stringcalculator

import "testing"

func TestZeroedString(t *testing.T) {
	n, err := Add("")
	assertNoError(t, err)
	assertEquals(t, n, 0)
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("Should not produce errors. Produced: %s", err)
	}
}

func assertEquals(t *testing.T, a int, b int) {
	t.Helper()
	if a != b {
		t.Fatalf("Want %d, found %d", b, a)
	}
}

func TestSingleNumber(t *testing.T) {
	n, err := Add("2")
	assertNoError(t, err)
	assertEquals(t, n, 2)
}

func TestTwoNumber(t *testing.T) {
	n, err := Add("4,5")
	assertNoError(t, err)
	assertEquals(t, n, 9)
}
