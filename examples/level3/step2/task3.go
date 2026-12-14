/*Программист Арсений разочаровался в астрологии, потому что ни одно из его предсказаний не сбылось. Теперь вместо гадания по звёздам он пользуется генератором случайных чисел, чтобы создавать предсказуемые случайности. Воспользуйтесь им и напишите функцию FindMaxMinInArray(array [10]int) (int, int), которая получает массив из десяти случайных целочисленных значений, находит максимальное и минимальное значения в массиве и возвращает их.*/

package main

import "fmt"

func FindMaxMinInArray(array [10]int) (int, int) {
	maxArray := array[0]
	minArray := array[0]
	for i := 1; i < len(array); i++ {
		if maxArray < array[i] {
			maxArray = array[i]
		}
		if minArray > array[i] {
			minArray = array[i]
		}
	}
	return maxArray, minArray
}

func main() {
	var array [10]int = [10]int{3, 3, 2, 6, 60, 0, 5, 1, 1, 9}
	fmt.Println(FindMaxMinInArray(array))
}
