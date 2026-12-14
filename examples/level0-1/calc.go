/*Напиши программу, которая постоянно ждёт команды пользователя.

Доступные команды:
- сложить — сложить два числа;
- вычесть — вычесть второе число из первого;
- умножить — умножить числа;
- разделить — разделить первое число на второе;
- выход — завершить программу.
Дополнительные условия:
- После команды программа запрашивает два числа.
- При делении на ноль выводит сообщение об ошибке.
- После выполнения операции возвращается к ожиданию новой команды.
- Результат выводится с двумя знаками после запятой.
Что потренируешь: for {}, switch, if/else, continue, return, fmt.Scan, fmt.Printf. */

package main

import (
	"fmt"
	"math"
	"strings"
)

func main() {
	for {
		fmt.Println("Доступные команды:\n- сложение\n- вычитание\n- умножение\n- деление\n- степень\n- выход\n")
		fmt.Print("Введите команду: ")
		var command string
		fmt.Scanln(&command)
		command = strings.ToLower(command)
		switch command {
		case "выход":
			return
		case "сложение", "вычитание", "умножение", "деление", "степень":
			var number1, number2 float64
			fmt.Println("Введите два числа")
			fmt.Print("Первое число: ")
			fmt.Scan(&number1)
			fmt.Print("Второе число: ")
			fmt.Scan(&number2)
			switch command {
			case "сложение":
				result := fmt.Sprintf("Результат сложения %.2f + %.2f = %.2f", number1, number2, number1+number2)
				fmt.Println(result)
			case "вычитание":
				result := fmt.Sprintf("Результат вычитания %.2f - %.2f = %.2f", number1, number2, number1-number2)
				fmt.Println(result)
			case "умножение":
				result := fmt.Sprintf("Результат умножения %.2f * %.2f = %.2f", number1, number2, number1*number2)
				fmt.Println(result)
			case "деление":
				if number2 == 0 {
					fmt.Println("Ошибка: деление на ноль невозможно.")
					continue
				}
				result := fmt.Sprintf("Результат деления %.2f / %.2f = %.2f", number1, number2, number1/number2)
				fmt.Println(result)
			case "степень":
				result := fmt.Sprintf("Результат возведения в степень %.2f ^ %.2f = %.2f", number1, number2, math.Pow(number1, number2))
				fmt.Println(result)
			}
		default:
			fmt.Println("Неизвестная команда. Пожалуйста, попробуйте снова.")
		}
	}
}
