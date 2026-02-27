package main

import "fmt"

func f_to_c() {
	var input float64
	fmt.Print("Ft:")
	fmt.Scan(&input)

	output := (input * 0.3048)
	fmt.Println("It's", output, "meter")
}
