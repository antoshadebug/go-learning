package main

import (
	"fmt"
	"lesson-01/examples/level4/step5/students"
)

func main() {
	var name string                   // Задание переменной name
	fmt.Println("Введите своё имя: ") // Вывод в консоль сообщения
	fmt.Scanln(&name)                 // считывание из консоли значения name

	var age int
	fmt.Println("Введите свой возраст: ")
	fmt.Scanln(&age)

	var mark float64
	fmt.Println("ВВедите средний бал по любимому предмету: ")
	fmt.Scanln(&mark)

	const secretNumber = 54423617

	fmt.Println(
		fmt.Sprintf(
			"Привет, тебе сейчас %d лет, а зовут тебя %s. Уникально число %d. Средняя оцена %f.",
			age,
			name,
			secretNumber,
			mark,
		),
	) // Вывод результата

	student1 := students.Student{}
	fmt.Println(student1)
}
