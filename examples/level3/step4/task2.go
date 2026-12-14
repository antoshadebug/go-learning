/*
В самом большом тайнике, ключ от которого вы помогли найти Арсению, оказалась целая гора NFT-артефактов. Помогите ему ещё раз и найдите общую сумму этих артефактов.

Напишите функцию SumOfValuesInMap(m map[int]int) int, которая возвращает сумму значений в мапе.
Формат ввода

Функция SumOfValuesInMap(m map[int]int) int
Примечания

Например, если передать функции SumOfValuesInMap(m map[int]int) int мапу [10:38 3:19], она должна вернуть число 57.
*/

package main

func SumOfValuesInMap(m map[int]int) int {
	sum := 0
	for _, value := range m {
		sum += value
	}
	return sum
}
