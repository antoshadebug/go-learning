/*
Придумывать надёжные пароли для десятков сервисов и сайтов — непростая задача. Программист Арсений просит помочь с ней.

Напишите программу, которая проверяет пароль на соответствие условиям. Для этого реализуйте функцию checkPassword, которая принимает на вход строку с паролем и возвращает true, если пароль им соответствует, и false, если нет.

Для проверки условий реализуйте дополнительную функцию hasMinimumLength, которая принимает на вход строку с паролем, минимальную длину пароля и проверяет, длиннее ли пароль необходимого значения. В функции hasMinimumLength эту проверку нужно выполнить со значением 8.

Также реализуйте функцию hasUpper, которая проверяет, есть ли в пароле хотя бы одна заглавная буква. Гарантируется, что на вход будут поданы только латинские буквы.

Все вспомогательные функции также возвращают true, если пароль соответствует условию, и false, если нет.
Формат ввода

Функции checkPassword(), hasMinimumLength() и hasUpper()
*/
package main

import "unicode"

func hasMinimumLength(pass string, minLen int) bool {
	passLen := len(pass)
	if passLen >= minLen {
		return true
	} else {
		return false
	}
}

func hasUpper(pass string) bool {
	for _, char := range pass {
		if unicode.IsUpper(char) == true {
			return true
		}
	}
	return false
}

func checkPassword(pass string) bool {
	minLen := hasMinimumLength(pass, 8)
	oneUpp := hasUpper(pass)
	if minLen == true && oneUpp == true {
		return true
	} else {
		return false
	}
}
