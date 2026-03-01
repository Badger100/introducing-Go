package main

import (
	"fmt"
)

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

	indexing()
	test_scr_av()
	slice_app()
	copy_elm()
	carta()
	elements()
	cars()

	exs()
}

//array indexing

func indexing() {
	var x [5]int
	x[4] = 100
	fmt.Println(x)
}

//avarage test score

func test_scr_av() {
	var x [5]float64
	x[0] = 98
	x[1] = 93
	x[2] = 77
	x[3] = 82
	x[4] = 83

	var total float64 = 0
	for i := 0; i < len(x); i++ {
		total += x[i]
	}
	fmt.Println(total / float64(len(x)))
	//fmt.Println(x)
}

//Slices

//x := make([]float64, 5)
//arr := [5]float64(1,2,3,4,5)
//x := arr[0:5]

//append

func slice_app() {
	slice1 := []int{1, 2, 3}
	slice2 := append(slice1, 4, 5)
	fmt.Println(slice1, slice2)
}

//copy

func copy_elm() {
	slice1 := []int{1, 2, 3}
	slice2 := make([]int, 2)
	copy(slice2, slice1)
	fmt.Println(slice1, slice2)
}

//MAPS

func carta() {
	x := make(map[string]int)
	x["key"] = 10

	fmt.Println(x["key"])
}

func elements() {
	elements := make(map[string]string)
	elements["H"] = "Hydrogen"
	elements["He"] = "Helium"
	elements["Li"] = "Lithium"
	elements["Be"] = "Berillium"
	elements["B"] = "Borom"
	elements["C"] = "Carbon"
	elements["N"] = "Nitrogen"
	elements["O"] = "Oxygen"
	elements["F"] = "Fluorine"
	elements["Ne"] = "Neon"

	fmt.Println(elements["Li"])

	if name, ok := elements["Ul"]; ok {
		fmt.Println(name, ok)
	}
}

func cars() {
	cars := map[string]map[string]string{
		"F": map[string]string{
			"brand":   "Ford",
			"country": "USA",
		},
		"H": map[string]string{
			"brand":   "Honda",
			"country": "Japan",
		},
		"T": map[string]string{
			"brand":   "Toyota",
			"country": "Japan",
		},
		"D": map[string]string{
			"brand":   "Dodge",
			"country": "USA",
		},
		"J": map[string]string{
			"brand":   "Jeep",
			"country": "USA",
		},
		"A": map[string]string{
			"brand":   "Abarth",
			"country": "Italy",
		},
	}

	if ca, ok := cars["T"]; ok {
		fmt.Println(ca["brand"], ca["country"])
	}
}

//exercies

func exs() {
	x := make([]int, 3, 9)
	fmt.Println(len(x))
}
