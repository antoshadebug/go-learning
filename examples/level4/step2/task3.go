/*

Команда Арсения получила заказ на большой проект. Команда уверена в своих силах, но пессимист Арсений заранее готовит код для записи ошибок и уверяет, что их будет предостаточно. Поможете ему подготовиться к худшему?

Создайте интерфейс Logger с методом Log(message string), который будет записывать сообщение в журнал. Создайте пользовательский тип LogLevel типа string, сделайте константные значения типа LogLevel со значениями Error и Info. Создайте структуру Log с полем Level типа LogLevel. Реализуйте метод Log с параметром типа string (текст ошибки), который в зависимости от текущего LogLevel выводит сообщение ERROR: *текст ошибки* или INFO: *текст ошибки*.
Формат ввода

Интерфейс Logger с методом Log(message string), пользовательский тип LogLevel типа string с значениями Error и Info, структура Log с полем Level типа LogLevel, реализующая этот интерфейс
*/

package main

import "fmt"

type LogLevel string

const (
	Error LogLevel = "ERROR"
	Info  LogLevel = "INFO"
)

type Log struct {
	Level LogLevel
}

type Logger interface {
	Log(message string)
}

func (l Log) Log(message string) {
	if l.Level == Error {
		fmt.Println("ERROR:", message)
	} else if l.Level == Info {
		fmt.Println("INFO:", message)
	}
}
