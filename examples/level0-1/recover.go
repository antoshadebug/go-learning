package main

import "fmt"

func exampleFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	// Какой-то код, в котором может возникнуть паника
}

func main() {
	fmt.Println("Start")
	defer func() { // Отложенный вызов recover()
		if r := recover(); r != nil { // Проверка, что recover() != nil (паника отловлена)
			fmt.Println("Recovered from panic:", r)
		}
	}()

	panic("Something went wrong") // Намеренный вызов паники
	fmt.Println("End")
}
