package main

import "fmt"

func fr_to_C() {
	var input int
	fmt.Print("Enter temp in Farenheit:")

	fmt.Scan(&input)

	output := ((input - 32) * 5 / 9)
	fmt.Println("Temperature in celsium: ", output)
}
