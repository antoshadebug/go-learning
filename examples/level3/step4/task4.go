/*

Как вы уже знаете, в телефоне Арсения очень много контактов. Он решил найти все повторяющиеся и подсчитать их. Помогите ему найти дубликаты.

Для этого напишите функцию CountingSort(contacts []string) map[string]int, которая принимает слайс строк и возвращает мапу, где ключ — это элемент слайса, а значение — количество его повторов.
Формат ввода

Функция CountingSort(contacts []string) map[string]int
*/

package main

func CountingSort(contacts []string) map[string]int {
	m := make(map[string]int)
	for i := 0; i < len(contacts); i++ {
		key := contacts[i]
		m[key]++
	}
	return m
}
