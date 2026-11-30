package model

import (
	"errors"
	"testing"
)

func TestMoneyDecimal(t *testing.T) {
	for raw, want := range map[string]Money{"0": 0, "7": 700, "0.01": 1, "365.2": 36520, "01.03": 103, "99999999.99": MaxMoney} {
		got, err := ParseMoney(raw)
		if err != nil || got != want {
			t.Errorf("ParseMoney(%q) = %v, %v", raw, got, err)
		}
		roundTrip, err := ParseMoney(got.String())
		if err != nil || roundTrip != want {
			t.Errorf("round trip %q = %v, %v", raw, roundTrip, err)
		}
	}
	for _, raw := range []string{"", "1.001", "1e2", "-0.01", "1.", "100000000", "0,03", "3.4.5", " 1", "+1", ".25", "18446744073709551616"} {
		if _, err := ParseMoney(raw); !errors.Is(err, ErrInvalid) {
			t.Errorf("очікувалася помилка для %q: %v", raw, err)
		}
	}
	var m Money
	if err := m.Scan([]byte("99.99")); err != nil || m*3 != 29997 {
		t.Fatalf("точність DECIMAL: %s, %v", m, err)
	}
	if err := m.Scan(99.99); err == nil {
		t.Fatal("помилково прийнято float64")
	}
}
