package main

import (
	"math"
	"testing"
)

func TestCelsiusConvert(t *testing.T) {
	var tests = []struct {
		name string
		val float64
		unit rune
		expRes float64
		expErr bool
	} {
		{"Celsius", 0, 'C', 0, false},
		{"Fahrenheit", 32, 'F', 0, false},
		{"Kelvin", 373.15, 'K', 100, false},
		{"Invalid unit", 100, 'X', 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := convertToCelsius(tt.val, tt.unit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			if !tt.expErr && math.Abs(res - tt.expRes) > 1e-6 {
				t.Errorf("got %v, expected %v", res, tt.expRes)
			}
		})
	}
}

func TestTargetConvert(t *testing.T) {
	var tests = []struct {
		name string
		celVal float64
		targetUnit rune
		expRes float64
		expErr bool
	} {
		{"Celsius", 0, 'C', 0, false},
		{"Fahrenheit", 0, 'F', 32, false},
		{"Fahrenheit Same", -40, 'F', -40, false},
		{"Invalid unit", 100, 'X', 0, true},
		{"Kelvin", -273.15, 'K', 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := convertToTarget(tt.celVal, tt.targetUnit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			if !tt.expErr && math.Abs(res - tt.expRes) > 1e-6 {
				t.Errorf("got %v, expected %v", res, tt.expRes)
			}
		})
	}
}

func TestAbsoluteZero(t *testing.T) {
	var tests = []struct {
		name string
		val float64
		srcUnit rune
		expRes bool
		expErr bool
	} {
		{"C - Exact", -273.15, 'C', true, false},
		{"C - Just below", -273.16, 'C', false, false},
		{"F - Exact", -459.67, 'F', true, false},
		{"F - Just below", -459.68, 'F', false, false},
		{"K - Exact", 0, 'K', true, false},
		{"K - Just below", -0.01, 'K', false, false},
		{"Invalid input", 0, 'X', false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			celVal, err := convertToCelsius(tt.val, tt.srcUnit)

			if (err != nil) != tt.expErr {
				t.Fatalf("unexpected error state: %v", err)
			}

			isValid := celVal >= (-273.15 - 1e-6)
			if !tt.expErr && isValid != tt.expRes {
				t.Errorf("got valid=%v (for celVal=%v), expected=%v", isValid, celVal, tt.expRes)
			}
		})
	}
}

