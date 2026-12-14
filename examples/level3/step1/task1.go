/*
Программист Арсений хочет оптимизировать свою программу.
Поскольку он много работает со строками, ему нужно узнать, сколько байтов они занимают и сколько символов содержат.
Напишите функцию CountLengthAndBytes(first, second string) string, которая считает общее количество символов (рун) в двух строках и их суммарное количество байт.
На выход программа должна вернуть строку: Объединённая строка: *объединённая строка из двух входных строк*.
Количество байт: *число байт*. Количество символов: *число символов*.
*/

package main

import (
	"fmt"
	"unicode/utf8"
)

func CountLengthAndBytes(first, second string) string {
	line := fmt.Sprintf("%s %s", first, second)
	countLenght := utf8.RuneCountInString(line)
	countByte := len(line)
	newFirstAndSecond := fmt.Sprintf("Объединённая строка: %s. Количество байт: %d. Количество символов: %d", line, countByte, countLenght)
	return newFirstAndSecond
}

func main() {
	name := "Антон"
	temp := "Привет"
	fmt.Println(CountLengthAndBytes(temp, name))

}
