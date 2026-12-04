package database

import "testing"

func TestNumericRoundTrip(t *testing.T) {
	for _, value := range []float64{0, 87.5, 100, 33.333} {
		got := FloatFromNumeric(NumericFromFloat(value))
		if got == nil || *got != RoundScore(value) {
			t.Errorf("%v: got %v", value, got)
		}
	}
	if FloatFromNumeric(NumericFromOptional(nil)) != nil {
		t.Error("null numeric must map to nil")
	}
}
