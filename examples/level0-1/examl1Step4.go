package main

import (
	"fmt"
)

func main() {
	var name1, name2, name3, name4, name5 = "-", "-", "-", "-", "-"
	var count int
	for {
		var input string
		fmt.Scan(&input)
		switch input {
		case "очередь":
			fmt.Printf("1. %s\n2. %s\n3. %s\n4. %s\n5. %s\n", name1, name2, name3, name4, name5)
			continue
		case "количество":
			fmt.Printf("Осталось свободных мест: %d\nВсего человек в очереди: %d\n", 5-count, count)
			continue
		case "конец":
			fmt.Printf("1. %s\n2. %s\n3. %s\n4. %s\n5. %s\n", name1, name2, name3, name4, name5)
			return
		}
		var number int
		fmt.Scan(&number)
		name := input
		switch {
		case number > 5 || number < 1:
			fmt.Printf("Запись на место номер %d невозможна: некорректный ввод\n", number)
		case count == 5:
			fmt.Printf("Запись на место номер %d невозможна: очередь переполнена\n", number)
		case number == 1:
			if name1 == "-" {
				name1 = name
				count++
			} else {
				fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", number)
			}
		case number == 2:
			if name2 == "-" {
				name2 = name
				count++
			} else {
				fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", number)
			}
		case number == 3:
			if name3 == "-" {
				name3 = name
				count++
			} else {
				fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", number)
			}
		case number == 4:
			if name4 == "-" {
				name4 = name
				count++
			} else {
				fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", number)
			}
		case number == 5:
			if name5 == "-" {
				name5 = name
				count++
			} else {
				fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", number)
			}
		}
	}
}
