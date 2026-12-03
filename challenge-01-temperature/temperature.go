package main

import (
	"fmt"
	"strings"
)

func toCelsiusFromSrc(value float64, srcUnit string) (float64, error) {
	switch strings.ToUpper(srcUnit) {
	case "C":
		return value, nil
	case "F":
		return (value - 32) * 5.0/9.0, nil
	case "K":
		return value - 273.15, nil
	default:
		return 0, fmt.Errorf("unsupported temperature unit: %q", srcUnit)
	}
}

func toTargetFromCelsius(value float64, targetUnit string) (float64, error) {
	switch strings.ToUpper(targetUnit) {
	case "C":
		return value, nil
	case "F":
		return (value * 9.0/5.0) + 32, nil
	case "K":
		return value + 273.15, nil
	default:
		return 0, fmt.Errorf("unsupported temperature unit: %q", targetUnit)
	}
}

func validateAbsoluteZero(celsiusVal float64) error {
	if celsiusVal < -273.15 {
		return fmt.Errorf("input temperature is below absolute zero, not allowed")
	}
	return  nil
}

func convert(inputValue float64, srcUnit, targetUnit string) (float64, error) {
	celsiusVal, err := toCelsiusFromSrc(inputValue, srcUnit)
	if err != nil {
		return 0, err
	}

	if err := validateAbsoluteZero(celsiusVal); err != nil {
		return 0, err
	}

	return toTargetFromCelsius(celsiusVal, targetUnit)
}

