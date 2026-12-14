/*Арсений знает себе цену. Он договорился с работодателем, что со следующего месяца будет получать не только зарплату, но и регулярные бонусы за успешно выполненные задачи. Напишите программу для идентификации Арсения как работника компании.

Создайте структуру Employee с полями name (string), position (string), salary (float64) и bonus (float64). Создайте метод CalculateTotalSalary для этой структуры, который будет рассчитывать общую зарплату работника (salary + bonus) по следующему формату:

Employee: Arseniy
Position: backend developer
Total Salary: 1000.02*/

package main

import "fmt"

type Employee struct {
	name     string
	position string
	salary   float64
	bonus    float64
}

func (e Employee) CalculateTotalSalary() {
	fmt.Printf("Employee: %s\nPosition: %s\nTotal Salary: %.2f", e.name, e.position, e.salary+e.bonus)
}
