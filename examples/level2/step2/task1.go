/*Напишите программу, в которой есть функция myFunc с переменной a, равной 1. Вызовите функцию в main и выведите в консоль значение её переменной.*/

package main

import "fmt"

func myFunc() int {
	a := 1
	return a
}

func main() {
	fmt.Println(myFunc())
}
