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

