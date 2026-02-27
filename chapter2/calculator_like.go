package main

import "fmt"

func main() {
	fmt.Println(32132 * 42452)

	fmt.Println("1 + 1 =", 1+1)
	fmt.Println("1 + 1 =", 1.0+1.0)

	fmt.Println(len("Hello, world!"))
	fmt.Println("Hello, " + "World!")
	fmt.Println(string("Hello, world!"[1]))
	greet := "Hello, World!"
	fmt.Println(greet[1])

	fmt.Println(true && true)
	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(true || true)
	fmt.Println(false && false)

}
