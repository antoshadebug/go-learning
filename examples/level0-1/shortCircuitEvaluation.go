package main

import "fmt"

func main() {
	var x int
	fmt.Scanln(&x)

	var y int
	fmt.Scanln(&y)

	// Условие, что x и y больше 0 одновременно
	if x > 0 && y > 0 {
		fmt.Println("Обе переменные больше нуля")
	}
	if x > 0 || y > 0 {
		fmt.Println("Как минимум одна переменная больше нуля")
	}
}
