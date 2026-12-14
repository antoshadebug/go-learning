/*
В прошлой задаче вы уже помогли программисту Арсению написать программу для проверки паролей. Но этого оказалось мало! Доработайте программу так, чтобы она сообщала, насколько хорош предъявленный пароль.

Реализуйте функции hasUpper и hasMinimumLength из прошлой задачи и добавьте к ним функцию hasLowerCase, которая проверяет наличие хотя бы одной строчной буквы, принимая на вход строку с паролем. Напишите функцию ratePassword, которая использует для проверки функции hasUpper, hasLowerCase и hasMinimumLength и, в зависимости от количества успешных проверок, возвращает строку Слабый пароль, Средний пароль или Сложный пароль (одна, две или три успешные проверки соответственно). Если успешно не пройдена ни одна из проверок, нужно вернуть строку: Пароль недостаточно безопасен, придумайте новый.

Все вспомогательные функции также возвращают true, если пароль соответствует условию, и false, если нет.
Формат ввода

Функции hasUpper, hasLowerCase, hasMinimumLength и ratePassword
*/
package main

import "unicode"

func hasMinimumLength2(pass string, minLen int) bool {
	passLen := len(pass)
	if passLen >= minLen {
		return true
	} else {
		return false
	}
}

func hasUpper2(pass string) bool {
	for _, char := range pass {
		if unicode.IsUpper(char) == true {
			return true
		}
	}
	return false
}

func hasLowerCase(pass string) bool {
	for _, char := range pass {
		if unicode.IsLower(char) == true {
			return true
		}
	}
	return false
}

func ratePassword(pass string) string {
	count := 0
	minLen := hasMinimumLength(pass, 8)
	oneUpp := hasUpper(pass)
	oneLower := hasLowerCase(pass)
	if minLen == true {
		count++
	}
	if oneUpp == true {
		count++
	}
	if oneLower == true {
		count++
	}
	switch count {
	case 1:
		return "Слабый пароль"
	case 2:
		return "Средний пароль"
	case 3:
		return "Сложный пароль"
	default:
		return "Пароль недостаточно безопасен, придумайте новый"
	}
}
