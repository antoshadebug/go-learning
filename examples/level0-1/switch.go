package main

import "fmt"

func main() {
	// Получение из консоли погоды
	var weather string
	fmt.Scanln(&weather)

	// Проверка с использованием switch
	switch weather {
    case "rain":
        fmt.Println("Погода дождливая")
    case "sunny":
        fmt.Println("Погода солнечная")
    default:
        fmt.Println("Погода не определена")
    }
} // switch с переменной позволяет проверять конкретное значение переменной и выполнять соответствующие действия в зависимости от этого значения.

package main

import "fmt"

func main() {
	// Получение из консоли числа
	var number int
	fmt.Scanln(&number)

	// Проверка с использованием switch без переменной
	switch {
	case number > 0:
		fmt.Println("Число больше нуля")
	case number < 0:
		fmt.Println("Число меньше нуля")
	default:
		fmt.Println("Число равно нулю")
	}
} // switch без переменной позволяет проверять условия, которые не зависят от конкретного значения переменной.

package main

import "fmt"

func main() {
	// Получение из консоли i
	var i int
	fmt.Scanln(&i)

	// Проверка с использованием switch c группировкой условий
	switch i {
    case 1, 2:
        fmt.Println("i равно 1 или 2")
    default:
        fmt.Println("i не равно ни 1, ни 2")
    }
} // switch с группировкой условий позволяет проверять несколько значений переменной в одном случае.