/*

Программист Арсений решил почистить свою телефонную книгу от лишних контактов. Напомним, в его списке контактов каждой фамилии (или имени, или нику) соответствует номер телефона. Хитроумный Арсений выяснил, что короткие контакты повторяются чаще всего (почему-то).

Помогите нашему герою почистить телефонную книгу. Создайте функцию DeleteLongKeys(m map[string]int) map[string]int, которая принимает мапу и возвращает новую, в которой присутствуют только те ключи, длина которых не меньше 6 символов.
Формат ввода

Функция DeleteLongKeys(m map[string]int) map[string]int
*/

package main

func DeleteLongKeys(m map[string]int) map[string]int {
	newM := make(map[string]int)
	for key, value := range m {
		if len(key) >= 6 {
			newM[key] = value
		}
	}
	return newM
}
