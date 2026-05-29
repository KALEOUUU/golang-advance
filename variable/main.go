package main

import (
	"fmt"
)

func main() {
	var firstName string = "Kale"

	var lastName string = "Morales"

	age := 25

	fmt.Println("Hello, " + firstName + " " + lastName + "! You are " + fmt.Sprint(age) + " years old.")
	fmt.Printf("Hello, %s %s! Kamu umur %d tahun.\n", firstName, lastName, age)

	// multi variable declaration
	var math, science, english int
	math, science, english = 90, 95, 97

	fmt.Printf("Math: %d, Science: %d, English: %d\n", math, science, english)

	// more simple multi variable declaration
	sport, biology, Civics := 85, 88, 92

	fmt.Printf("Sport: %d, Biology: %d, Civics: %d\n", sport, biology, Civics)

	// _ is used to ignore a variable
	_ = "This variable will be ignored"
	name, _ := "Kale", "Morales"
	fmt.Printf("Name: %s\n", name)

	ujang := new(string)
	fmt.Println(*ujang)
}