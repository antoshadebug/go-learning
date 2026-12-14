/*
Арсению в руки попал набор ключей–кодов от виртуальных тайников и их номера. Помогите ему найти самый большой ключ — ведь чем он больше, тем больше тайник!

Напишите функцию FindMaxKey(m map[int]int) int, которая принимает мапу и возвращает значение наибольшего ключа.
Формат ввода

Функция FindMaxKey(m map[int]int) int
Примечания

Например, если передать функции FindMaxKey(m map[int]int) int мапу [10:37 3:19], она должна вернуть число 10.

*/

package main

import "fmt"

func FindMaxKey(m map[int]int) int {
	maxKey := 0
	if len(m) == 0 {
		return maxKey
	}
	for key := range m {
		maxKey = key
		break
	}
	for key := range m {
		if key > maxKey {
			maxKey = key
		}
	}
	return maxKey
}

func main() {
	m := map[int]int{10: 37, 3: 19}
	fmt.Println(FindMaxKey(m)) // Output: 10

	m = map[int]int{5: 12, 8: 20, 2: 15}
	fmt.Println(FindMaxKey(m)) // Output: 8

	m = map[int]int{1: 5, 4: 10, 7: 15}
	fmt.Println(FindMaxKey(m)) // Output: 7
}
