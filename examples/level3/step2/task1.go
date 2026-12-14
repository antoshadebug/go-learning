/*
Офис, в котором работает Арсений и его команда, небольшой и весь заставлен мебелью. Погулять по нему не получится — в длину там всего пять шагов до
стены и ещё пять обратно. Сосчитайте эти пять обратных шагов.
Напишите функцию FiveSteps(array [5]int) [5]int, которая принимает массив из пяти целочисленных элементов.
Программа должна возвращать значения элементов массива в обратном порядке.
*/

package main

import "fmt"

func FiveSteps(array [5]int) [5]int {
	var newArray [5]int
	j := 0
	for i := len(array) - 1; i >= 0; i-- {
		newArray[j] = array[i]
		j++
	}
	return newArray
}

func main() {
	var array [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println(FiveSteps(array))
}
