package main

import (
	"fmt"
	"unicode"
)

func convertToCelsius(val float64, unit rune) float64 {
	var calculatedVal float64

	switch unit {
	case 'C':
		calculatedVal = val
	case 'F':
		calculatedVal = (val - 32) * 5.0 / 9.0
	case 'K':
		calculatedVal = val - 273.15
	}

	return calculatedVal
}

func convertToTarget(celVal float64, targetUnit rune) float64 {
	var targetVal float64

	switch targetUnit {
	case 'C':
		targetVal = celVal
	case 'F':
		targetVal = (celVal * 9.0 / 5.0) + 32
	case 'K':
		targetVal = celVal + 273.15
	}

	return targetVal
}

func main() {
	var srcVal, targetVal float64
	var srcUnit, targetUnit rune
	var srcUnitStr, targetUnitStr string

	fmt.Print("Enter temperature value: ")
	_, err := fmt.Scanf("%f\n", &srcVal)
	if err != nil {
		fmt.Println("Invalid input value! Only numbers are allowed.")
		return
	}

	fmt.Print("Enter source unit: ")
	fmt.Scanf("%c\n", &srcUnit)
	srcUnit = unicode.ToUpper(srcUnit)
	srcUnitStr = string(srcUnit)

	if srcUnit != 'C' && srcUnit != 'F' && srcUnit != 'K' {
		fmt.Printf("%c is not a valid unit\n", srcUnit)
		return
	} else if srcUnit != 'K' {
		srcUnitStr = "°" + srcUnitStr
	}

	fmt.Print("Enter target unit: ")
	fmt.Scanf("%c\n", &targetUnit)
	targetUnit = unicode.ToUpper(targetUnit)
	targetUnitStr = string(targetUnit)

	if targetUnit != 'C' && targetUnit != 'F' && targetUnit != 'K' {
		fmt.Printf("%c is not a valid unit\n", targetUnit)
		return
	} else if targetUnit != 'K' {
		targetUnitStr = "°" + targetUnitStr
	}

	celVal := convertToCelsius(srcVal, srcUnit)

	// check for absolute zero
	if celVal < -273.15 {
		fmt.Println("Error: Temperature cannot be below absolute zero (-273.15°C / -459.67°F / 0K)")
		return
	}

	targetVal = convertToTarget(celVal, targetUnit)

	fmt.Printf("\n%.2f %s = %.2f %s\n", srcVal, srcUnitStr, targetVal, targetUnitStr)
}
