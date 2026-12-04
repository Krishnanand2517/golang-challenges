package main

import (
	"math"
	"testing"
)

const tolerance = 1e-6

func assertClose(t *testing.T, res, want float64) {
	t.Helper()

	if math.IsNaN(res) || math.Abs(res - want) > tolerance {
		t.Errorf("got %v, expected %v", res, want)
	}
}

func TestCelsiusConvert(t *testing.T) {
	var tests = []struct {
		name string
		val float64
		unit string
		expRes float64
		expErr bool
	} {
		{"Celsius", 0, "C", 0, false},
		{"Fahrenheit", 32, "F", 0, false},
		{"Kelvin", 373.15, "K", 100, false},
		{"Invalid unit", 100, "X", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := toCelsiusFromSrc(tt.val, tt.unit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			if !tt.expErr {
				assertClose(t, res, tt.expRes)
			}
		})
	}
}

func TestTargetConvert(t *testing.T) {
	var tests = []struct {
		name string
		celVal float64
		targetUnit string
		expRes float64
		expErr bool
	} {
		{"Celsius", 0, "C", 0, false},
		{"Fahrenheit", 0, "F", 32, false},
		{"Fahrenheit Same", -40, "F", -40, false},
		{"Invalid unit", 100, "X", 0, true},
		{"Kelvin lowercase", -273.15, "k", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := toTargetFromCelsius(tt.celVal, tt.targetUnit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			if !tt.expErr {
				assertClose(t, res, tt.expRes)
			}
		})
	}
}

func TestAbsoluteZero(t *testing.T) {
	var tests = []struct {
		name string
		val float64
		srcUnit string
		expRes bool
		expErr bool
	} {
		{"C - Exact", -273.15, "C", true, false},
		{"C - Just below", -273.16, "C", false, false},
		{"F - Exact", -459.67, "F", true, false},
		{"F - Just below", -459.68, "F", false, false},
		{"K - Exact", 0, "K", true, false},
		{"K - Just below", -0.01, "K", false, false},
		{"Invalid input", 0, "X", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			celVal, err := toCelsiusFromSrc(tt.val, tt.srcUnit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			err = validateAbsoluteZero(celVal)
			if isValid := (err == nil); !tt.expErr && isValid != tt.expRes {
				t.Errorf("got valid=%v (for celVal=%v), expected=%v", isValid, celVal, tt.expRes)
			}
		})
	}
}

func TestConvert(t *testing.T) {
	var tests = []struct {
		name string
		val float64
		srcUnit string
		targetUnit string
		expRes float64
		expErr bool
	}{
		{"C to F", 100, "C", "F", 212, false},
		{"F to C", 32, "F", "C", 0, false},
		{"C to K", 100, "C", "K", 373.15, false},
		{"F to K", 212, "F", "K", 373.15, false},
		{"K to F", 300, "K", "F", 80.33, false},
		{"Same unit", 23, "C", "C", 23, false},
		{"F abs. zero", -459.67, "F", "K", 0, false},
		{"Invalid src unit", 100, "X", "C", 0, true},
		{"Invalid target unit", 100, "C", "Y", 0, true},
		{"Below abs. zero", -300, "C", "K", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := convert(tt.val, tt.srcUnit, tt.targetUnit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			if !tt.expErr {
				assertClose(t, res, tt.expRes)
			}
		})
	}
}

