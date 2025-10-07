package stringcalculator

import (
	"fmt"
	"testing"
)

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

func TestMoreNumbers(t *testing.T) {
	table := []struct {
		input  string
		result int
	}{
		{
			input:  "2,2,6,7",
			result: 17,
		},
		{
			input:  "1,21,6,1,0,1",
			result: 30,
		},
		{
			input:  "4,1,2,9,10",
			result: 26,
		},
	}

	for i, el := range table {
		t.Run(fmt.Sprintf("subtest %d", i), func(t *testing.T) {
			n, err := Add(el.input)
			assertNoError(t, err)
			assertEquals(t, n, el.result)
		})
	}
}

func TestNewLiner(t *testing.T) {
	n, err := Add("1\n2,3")
	assertNoError(t, err)
	assertEquals(t, n, 6)
}

func TestWithCustomDelimiter(t *testing.T) {
	n, err := Add("//;\n1;2;4")
	assertNoError(t, err)
	assertEquals(t, n, 7)
}

func TestWithNegatives(t *testing.T) {
	_, err := Add("-2,2,1,-5")
	if err == nil {
		t.Fatalf("Expected error")
	}
}
