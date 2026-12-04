package main

import "testing"

func TestUnitLabel(t *testing.T) {
	tests := []struct {
		unit string
		want string
	}{
		{"C", "°C"},
		{"F", "°F"},
		{"K", "K"},
		{"c", "°C"},
		{"k", "K"},
	}

	for _, tt := range tests {
		t.Run(tt.unit, func(t *testing.T) {
			res := unitLabel(tt.unit)

			if res != tt.want {
				t.Errorf("got %q, expected %q", res, tt.want)
			}
		})
	}
}

