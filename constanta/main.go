package main

import "fmt"

func main() {
	// constanta is a variable that cannot be changed after it is declared

	const holderName string = "Kale"
	fmt.Println("Holder Name:", holderName)

	// multiple constanta declaration
	const (
		length = 10
		width  = 5
		height = 8
		isSquare = true
		numeric uint8 = 255
		floatNum = 2.2
	)

	// try 
	const (
		today string = "Monday"
		now
		isWeekend bool = false
	)

	fmt.Println(now)
}
