package main

import (
	"fmt"
	"math"
)

// Название         Параметры с типом
func findDiscriminant(a, b, c float64) {
	// Тело функции
	discriminant := math.Pow(b, 2) - 4.0*a*c // Вычисления дискриминанта по формуле D = b^2 - 4*a*c
	fmt.Println(discriminant)
}

// Задание функции вычисления x вершины параболы
func findXParabolaVertex(a, b float64) {
	x := -b / (2 * a) // Вычисление x вершины параболы
	fmt.Print(fmt.Sprintf("x вершина = %.2f", x))
}

// Задание функции вычисления y вершины параболы
func findYParabolaVertex(a, b, c float64) {
	discriminant := math.Pow(b, 2) - 4.0*a*c // Вычисления дискриминанта
	y := -discriminant / (4 * a)             // Вычисление y вершины параболы
	fmt.Print(fmt.Sprintf("y вершина = %.2f", y))
}

func main() {
	findDiscriminant(1, -3.0, 2) // a = 1  b = -3.0  c = 2
	// Вывод: 1

	findDiscriminant(1, 4.0, 2) // a = 1  b = 4.0   c = 2
	// Вывод: 8

	findXParabolaVertex(1, -3.0) // a = 1  b = -3.0
	fmt.Print("; ")

	findYParabolaVertex(1, -3.0, 2) // a = 1  b = -3.0  c = 2
}
