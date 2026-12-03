package main

import (
	"fmt"
	"strings"
)

func unitLabel(unit string) string {
	unit = strings.ToUpper(unit)

	if unit == "K" {
		return "K"
	}
	return "°" + unit
}

func main() {
	var srcVal float64
	var srcUnit, targetUnit string

	fmt.Print("Enter temperature value: ")
	if _, err := fmt.Scanf("%f\n", &srcVal); err != nil {
		fmt.Println("Invalid input value:", err)
		return
	}

	fmt.Print("Enter source unit (C/F/K): ")
	if _, err := fmt.Scanf("%s\n", &srcUnit); err != nil {
		fmt.Println("Invalid source input:", err)
		return
	}

	fmt.Print("Enter target unit (C/F/K): ")
	if _, err := fmt.Scanf("%s\n", &targetUnit); err != nil {
		fmt.Println("Invalid target input:", err)
		return
	}

	targetVal, err := convert(srcVal, srcUnit, targetUnit)
	if (err != nil) {
		fmt.Println("Conversion failed:", err)
		return
	}

	fmt.Printf("\n%.2f %s = %.2f %s\n", srcVal, unitLabel(srcUnit), targetVal, unitLabel(targetUnit))
}

