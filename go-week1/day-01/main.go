package main

import "fmt"

func main() {
	var name string = "Vladislav"
	age := 24
	height := 1.76
	isStudent := false
	const country = "Vietnam"

	var emptyName string
	var zeroAge int
	var zeroHeight float64
	var isOnline bool

	fmt.Println(name)
	fmt.Println("Age:", age)
	fmt.Println("Height:", height)
	fmt.Println("Is Student:", isStudent)
	fmt.Println("Country:", country)

	fmt.Println("Empty Name:", emptyName)
	fmt.Println("Zero Age:", zeroAge)
	fmt.Println("Zero Height:", zeroHeight)
	fmt.Println("Is Online:", isOnline)

}
