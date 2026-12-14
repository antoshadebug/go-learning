/*
Программист Арсений любит числа, а вот его друг Артём — нет. Они хотят решать домашку вместе, но всё время ссорятся из-за несходства вкусов.
Помогите им и напишите функцию NumbersToLetters(input string) string, которая получает на вход пример в виде цифр и арифметических знаков,
заменяет их на слова и возвращает. Замена должна происходить так:
*/

package main

import "fmt"

func NumbersToLetters(input string) string {
	var result string
	for _, char := range input {
		switch char {
		case '0':
			result += "ноль"
		case '1':
			result += "один"
		case '2':
			result += "два"
		case '3':
			result += "три"
		case '4':
			result += "четыре"
		case '5':
			result += "пять"
		case '6':
			result += "шесть"
		case '7':
			result += "семь"
		case '8':
			result += "восемь"
		case '9':
			result += "девять"
		case '+':
			result += "плюс"
		case '-':
			result += "минус"
		case '*':
			result += "умножить на"
		case '/':
			result += "разделить на"
		default:
			result += string(char)
		}
	}
	return result
}

func main() {
	fmt.Println(NumbersToLetters("(1 + 2) * 3 / 8"))
}
