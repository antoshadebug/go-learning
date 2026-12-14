package main

import "fmt"

/*func main() {
	for i := 0; i < 10; i++ {
		if i == 5 {
			break // Прерывание цикла, если i равно 5
		}
		fmt.Println(i)
	}
}

func main() {
	for i := 0; i < 10; i++ {
		if i == 5 {
			continue // Пропуск итерации, если i равно 5
		}
		fmt.Println(i)
	}
}

func main() {
	for i := 0; i < 10; i++ {
		if i%2 == 0 { // Проверка, что число чётное (остаток от деления на 2 равен 0)
			continue
		}
		fmt.Println(i)
	}
} // идёт проверка числа на чётность, если число чётное, то оно пропускается и не выводится в консоль.

func main() {
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			if i*j > 20 { // Проверка, что произведение больше 20
				continue
			}
			fmt.Println(i * j)
		}
	}
} // идёт проверка произведения чисел i и j, если произведение больше 20, то оно пропускается и не выводится в консоль.

func main() {
	for {
		var input string
		fmt.Scanln(&input)

		if input == "exit" {
			break
		}
	}
} // бесконечный цикл, который будет продолжаться до тех пор, пока пользователь не введёт "exit".
// ctrl + C позволяет прервать выполнение программы в терминале, если пользователь не введёт "exit".

func main() {
	for i, letter := range "Hello, world!" {
		fmt.Println(i, string(letter))
	}
} // идёт перебор символов строки "Hello, world!" с использованием range, где i - индекс символа, а letter - сам символ.

func main() {
	s := "Hello, world!"
	for i := 0; i < len(s); i++ {
		fmt.Println(i, string(s[i]))
	}
} // идёт перебор символов строки "Hello, world!" с использованием цикла for, где i - индекс символа, а s[i] - сам символ.

func main() {
	for _, letter := range "Hello, world!" {
		fmt.Println(string(letter)) // Приведение числа к типу string и вывод в консоли
	}
} // идёт перебор символов строки "Hello, world!" с использованием range, где letter - сам символ, а индекс игнорируется с помощью _.
