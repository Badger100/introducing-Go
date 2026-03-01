package main

import "fmt"

func main() {
	//xs := []float64{98, 93, 77, 82, 82}
	nums := []float64{1, 2, 3, 4, 5}
	/*
		total := 0.0

		for _, v := range xs {
			total += v
		}*/
	fmt.Println(avarages(nums))
	//Closure func

	add := func(x, y int) int {
		return x + y
	}

	fmt.Println(add(50, 52))
	x := 0
	increment := func() int {
		x++
		return x
	}
	fmt.Println(increment())
	fmt.Println(increment())

	nextEvent := makeEvenGenerator()
	fmt.Println(nextEvent())
	fmt.Println(nextEvent())
	fmt.Println(nextEvent())
	fmt.Println(nextEvent())

	fmt.Println(factorial(6))

	safeHandler()

	x = 5
	zero(&x)
	fmt.Println(x)

	fmt.Println(evenf__oddt(1))
}

func zero(x *int) {

	*x = 0

}

func avarages(xs []float64) float64 {
	//xs := []float64{98, 93, 77, 82, 82}
	total := 0.0

	for _, v := range xs {
		total += v
	}
	return total / float64(len(xs))
}

func makeEvenGenerator() func() uint {
	i := uint(0)

	return func() (ret uint) {
		ret = i
		i += 2
		return
	}
}

func factorial(x uint) uint {
	if x == 0 {
		return 1
	}
	return x * factorial(x-1)

}

func safeHandler() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Request failed:", r)
		}
	}()

	// risky code
	panic("database exploded")
}

func evenf__oddt(x int) bool {
	if (x % 2) == 0 {
		return true
	} else {
		return false
	}
}
