package main

import "fmt"

func main() {
	x := []int{
		48, 96, 86, 68,
		57, 82, 63, 70,
		37, 34, 83, 27,
		19, 97, 9, 17,
	}
	elm := x[0]
	//fmt.Println(x[15])
	for i := 0; i < len(x); i++ {
		if elm > x[i] {
			elm = x[i]
		}
	}
	fmt.Println(elm)

}
