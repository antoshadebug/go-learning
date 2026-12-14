package main

import (
	"fmt"
	"time"
)

func main() {
	var inputOne string
	fmt.Scanln(&inputOne)

	var inputTwo string
	fmt.Scanln(&inputTwo)

	parsedTimeOne, _ := time.Parse("2006-01-02", inputOne)
	parsedTimeTwo, _ := time.Parse("2006-01-02", inputTwo)

	yearsOne := parsedTimeOne.Year()
	yearsTwo := parsedTimeTwo.Year()

	difference := yearsOne - yearsTwo

	fmt.Printf("%d year ago", difference)
}

/*

Программист Арсений мечтает создать машину времени. Конечно, работа не простая, но кто-то же должен это сделать. Арсений решил начать с малого и хочет написать код, который будет выводить информацию, на сколько лет в будущее он переместился.

Напишите программу, которая считывает с консоли время будущего и настоящего и возвращает указание, сколько лет «назад» был нынешний год. Строка должна выглядеть так: X year ago
Формат ввода

Время в формате yyyy-MM-dd

Время в формате yyyy-MM-dd
Формат вывода - Строка
Пример
Ввод 	         Вывод

2024-01-04 		25 year ago
1999-05-03

*/
