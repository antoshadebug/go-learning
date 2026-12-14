/*
Программист Арсений любит ASCII и терпеть не может другие виды кодировок.
Напишите функцию CheckOnlyASCII(s string) bool, которая проверяет, символы какой кодировки содержатся в строке,
и возвращает true, если все они в ASCII, а false, если нет.
*/

package main

import (
	"fmt"
	"unicode"
)

func CheckOnlyASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return false
		}
	}
	return true
}

func main() {
	var result string
	if CheckOnlyASCII("Hello") {
		result = "Nice"
	} else {
		result = "Minus"
	}
	fmt.Println(result)
}
