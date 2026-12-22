package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Сумма чисел от 1 до n
	n := 10
	sum := sumNumbers(n)

	fmt.Println("Sum:", sum)

	// Деление без ошибки
	result, err := divide(10, 2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	// Деление на ноль
	result, err = divide(10, 0)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	// Преобразование строки в число
	ageText := "24"

	age, err := strconv.Atoi(ageText)

	if err != nil {
		fmt.Println("Invalid number:", err)
	} else {
		fmt.Println("Next year:", age+1)
	}

	// Проверка некорректной строки
	ageText = "hello"

	age, err = strconv.Atoi(ageText)

	if err != nil {
		fmt.Println("Invalid number:", err)
	} else {
		fmt.Println("Next year:", age+1)
	}
}

func sumNumbers(n int) int {
	sum := 0

	for i := 1; i <= n; i++ {
		sum += i
	}

	return sum
}

func divide(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero is not allowed")
	}
	return a / b, nil
}
