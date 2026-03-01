package main

import "fmt"

func main() {
	var input float64
	fmt.Print("Ft to metr:")
	fmt.Scan(&input)

	output := (input * 0.3048)
	fmt.Println("It's", output, "meter")
	fr_to_C()
}

func fr_to_C() {
	var input int
	fmt.Print("Enter temp in Farenheit:")

	fmt.Scan(&input)

	output := ((input - 32) * 5 / 9)
	fmt.Println("Temperature in celsium: ", output)
}
