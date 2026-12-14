/*

Библиотеке нужно не только выдавать книги читателям, но и ежемесячно отчитываться о работе. Вам с программистом Арсением нужно создать систему генерации отчётов.

Разработайте программу, которая будет создавать отчёты о пользователях. Внутри у неё должны быть структуры User с данными о пользователях и Report, которая встраивает в себя структуру User. Отчёты о пользователях должны выводиться на основе данных этих структур.

Создайте структуру User с полями:

    ID (int)
    Name (string)
    Email (string)
    Age (int)

Реализуйте структуру Report, которая встраивает в себя User и добавляет поля:

    ReportID (int)
    Date (string)

Добавьте функцию CreateReport(user User, reportDate string) Report, которая принимает пользователя и дату и возвращает отчёт с заполненными данными. Уникальный ReportID можно сгенерировать, например, с учётом времени регистрации (ReportID может быть произвольным, на ваш вкус).

Создайте функцию GenerateUserReports(users []User, reportDate string) []Report, которая принимает список пользователей и дату и возвращает список отчётов о пользователях. Для каждого пользователя в списке создайте отчёт с помощью функции CreateReport и добавьте его в итоговый список.
Формат ввода

Структуры User и Report, а также функции CreateReport(user User, reportDate string) Report и GenerateUserReports(users []User, reportDate string) []Report
*/

package main

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

type Report struct {
	ReportID int
	Date     string
	User
}

func CreateReport(user User, reportDate string) Report {
	return Report{ReportID: 1, Date: reportDate, User: user}
}

func GenerateUserReports(users []User, reportDate string) []Report {
	reports := []Report{}
	for _, char := range users {
		report := CreateReport(char, reportDate)
		reports = append(reports, report)
	}
	return reports
}
