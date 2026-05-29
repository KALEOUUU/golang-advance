package main

import "fmt"

func main() {
	const pi float64 = 3.14
	var height float64 = 10

	fmt.Println("the area of the circle is: ", (pi * height)/2)

	var value = (((2 + 6) % 3) * 4 - 2) / 3

	var isEqual = (value == 2)
	fmt.Println("the value is: ", value)
	fmt.Println("the value is equal to 2: ", isEqual)

	// logical operator

	var left = false
	var right = true

	var leftAndRight = left && right
	fmt.Printf("left && right \t(%t) \n", leftAndRight)

	var leftOrRight = left || right
	fmt.Printf("left || right \t(%t) \n", leftOrRight)

	var leftReverse = !left
	fmt.Printf("!left \t\t(%t) \n", leftReverse)
}
