package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(math.Pi)             // Вывод числа Пи
	fmt.Println(math.E)              // Вывод числа Эйлера
	fmt.Println(math.Sqrt2)          // Вывод квадратного корня из 2
	fmt.Println(math.Abs(-1.0))      // Вывод модуля числа -1.0
	fmt.Println(math.Min(-1.0, 1.0)) // Вывод минимального числа из -1.0 и 1.0
	fmt.Println(math.Max(-1.0, 1.0)) // Вывод максимального числа из -1.0 и 1.0
	fmt.Println(math.Sqrt(2.0))      // Вывод квадратного корня из 2
	fmt.Println(math.Sin(45.0))      // Вывод синуса числа 45.0
	fmt.Println(math.Pow(2.0, 3.0))  // Вывод числа 2.0 в степени 3.0
	fmt.Println(math.Ceil(5.3))      // Вывод числа 5.3 округленного в большую сторону
	fmt.Println(math.Floor(5.3))     // Вывод числа 5.3 округленного в меньшую сторону
	fmt.Println(math.Round(5.3))     // Вывод числа 5.3 округленного до ближайшего целого числа
	fmt.Println(math.Round(5.7))     // Вывод числа 5.7 округленного до ближайшего целого числа
}
