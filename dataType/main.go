package main

import "fmt"

func main () {
	// normal number declaration

	var positiveNumber uint = 89
	var negativeNumber = -123

	fmt.Printf("Positive Number: %d\n", positiveNumber)
	fmt.Printf("Negative Number: %d\n", negativeNumber)
	
	// decimal number declaration
	var decimalNumber = 3.14

	fmt.Printf("Decimal Number: %f\n", decimalNumber)
	fmt.Printf("Decimal Number: %.2f\n", decimalNumber)

	// boolean declaration
	var isEnable bool = true
	fmt.Printf("Is Enable: %t\n", isEnable)

	// nill value

	/* 
	string = "",
	bool = false,
	int = 0,
	float = 0.0,
	complex = 0 + 0i,
	*/
}
