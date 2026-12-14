/*
Программист Арсений любит делать покупки в интернете: сидишь себе, выбираешь, что нравится, а цены суммируются сами. Кто же написал такую замечательную программу? Конечно, Арсений! И вы тоже сможете её создать.
Напишите функцию SumOfArray(array [6]int) int, которая получает массив из шести целочисленных элементов и возвращает их сумму.
Например, если передать функции SumOfArray(array [6]int) int массив [1 2 3 4 5 6], она должна вернуть число 21.
*/

package main

import "fmt"

func SumOfArray(array [6]int) int {
	sumArray := 0
	for i := 0; i < len(array); i++ {
		sumArray += array[i]
	}
	return sumArray
}

func main() {
	array := [6]int{3, 4, 6, 7, 1, 1}
	fmt.Println(SumOfArray(array))
}
