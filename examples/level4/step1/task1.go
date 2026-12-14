/*Арсений задумался: «Какая информация отличает меня от моего друга Артёма? А нас обоих от других людей?» Наш герой пришел к выводу, что ключевые различия кроются в имени, возрасте и домашнем адресе.

Создайте структуру Person с полями name (string), age (int) и address (string). Запрограммируйте метод PrettyPrint() для этой структуры, который будет выводить информацию о человеке на экран в таком формате:

Name: Арсений
Age: 20
Address: Москва*/

package main

import "fmt"

type Person struct {
	name    string
	age     int
	address string
}

func (p Person) PrettyPrint() {
	fmt.Printf("Name: %s\nAge: %d\nAddress: %s", p.name, p.age, p.address)
}
