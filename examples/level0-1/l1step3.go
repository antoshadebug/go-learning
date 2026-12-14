// циклы, прерывания циклов, range
// 1.Доработайте задачу «Go или не Go, вот в чём вопрос»: напишите программу, которая принимает на вход 5 строк и, если это строка Go,
// выводит: Go!, а если нет, то: Я знаю только Go!
// 2.Напишите программу, которая принимает на вход число N, а затем N чисел (баллов) и выводит оценку по шкале: 90-100 – 5, 75-89 – 4, 50-74 – 3, 0-49 – 2.
// Если число не попадает в диапазон от 0 до 100, то выводится сообщение: «Неверный балл».
// 3. Напишите программу, которая принимает на вход число N, а затем N чисел (стоимости товаров) и скидку в процентах.
// Программа должна вычислить общую стоимость товаров с учётом скидки и вывести результат с точностью до трёх знаков после запятой.
package main

import (
	"fmt"
)

/*func main() {
	for i := 0; i < 5; i++ {
		var input string
		fmt.Scanln(&input)
		if input != "Go" {
			fmt.Println("Я знаю только Go!")
			continue
		}
		fmt.Println("Go!")
	}
}*/

/*func main() {
	var N int
	fmt.Scanln(&N)
	for i := 0; i < N; i++ {
		var input float64
		fmt.Scanln(&input)
		switch {
		case input <= 100 && input >= 90:
			fmt.Println("5")
		case input <= 89 && input >= 75:
			fmt.Println("4")
		case input <= 74 && input >= 50:
			fmt.Println("3")
		case input <= 49 && input >= 0:
			fmt.Println("2")
		default:
			fmt.Println("Неверный балл")
		}
	}
}*/

/*func main() {
	var N int
	fmt.Scanln(&N)
	var sale int
	fmt.Scanln(&sale)
	var total float64
	for i := 0; i < N; i++ {
		var count float64
		fmt.Scanln(&count)
		total += count
	}

	result := total * (100 - float64(sale)) / 100
	result = math.Round(result*1000) / 1000
	fmt.Println(result)
}*/

/*func main() {
	for {
		var input string
		fmt.Scanln(&input)
		switch {
		case input == "Да" || input == "да":
			fmt.Println("Поражение")
			return
		case input == "Нет" || input == "нет":
			fmt.Println("Поражение")
			return
		case input == "Чёрный" || input == "чёрный":
			fmt.Println("Поражение")
			return
		case input == "Белый" || input == "белый":
			fmt.Println("Поражение")
			return
		default:
			fmt.Println("Игра продолжается")
		}
	}
}*/

/*func main() {
	var number int
	fmt.Scanln(&number)
	var repeat string
	fmt.Scanln(&repeat)
	var count int
	for i := 0; i < number; i++ {
		var word string
		fmt.Scan(&word)
		if strings.ToLower(repeat) == strings.ToLower(word) {
			count++
		}
	}
	fmt.Println(count)
}*/

func main() {
	var word string
	fmt.Scanln(&word)
	var result string
	for _, letter := range word {
		if letter != 'а' && letter != 'о' {
			result += string(letter)
		}
	}
	fmt.Println(result)
}
