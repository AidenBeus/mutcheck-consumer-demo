package calculator

import "testing"

func TestIsAdult(t *testing.T) {
	if !IsAdult(18) {
		t.Fatal("18 should be an adult")
	}
	if IsAdult(17) {
		t.Fatal("17 should not be an adult")
	}
}
