package main

import (
	"fmt"
	"unicode"
)

func main() {
	var srcVal float64
	var srcUnit rune

	fmt.Print("Enter temperature value: ")
	fmt.Scanf("%f\n", &srcVal)

	fmt.Print("Enter source unit: ")
	fmt.Scanf("%c\n", &srcUnit)
	srcUnit = unicode.ToUpper(srcUnit)

	if srcUnit != 'K' {
		fmt.Printf("You entered: %f°%c\n", srcVal, srcUnit)
	} else {
		fmt.Printf("You entered: %f %c\n", srcVal, srcUnit)
	}
}

