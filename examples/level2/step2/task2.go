/*
Арсений работает над проектом, в котором приходится часто решать квадратные уравнения. Он мог бы и сам написать функцию для их вычисления, но сильно занят (спит без задних ног).

Помогите Арсению: напишите калькулятор для вычисления корней квадратного уравнения. Для этого напишите функцию SquareRoots(a, b, c float64) (float64, float64), которая получает на вход три коэффициента квадратного уравнения и возвращает его корни по возрастанию (если корень один, то два одинаковых числа) или два числа 0, если корней нет. Для вычисления дискриминанта напишите вспомогательную функцию findDiscriminant так, как это сделано на занятии.
Формат ввода

Функции SquareRoots(a, b, c float64) (float64, float64) и findDiscriminant(a, b, c float64) float64
*/

package main

import "math"

func findDiscriminant(a, b, c float64) float64 {
	var discriminant float64
	discriminant = math.Pow(b, 2.0) - 4*a*c
	return discriminant
}

func SquareRoots(a, b, c float64) (float64, float64) {
	var korenOne, korenTwo float64
	discriminant := findDiscriminant(a, b, c)
	if discriminant > 0 {
		korenOne = (-b + math.Sqrt(discriminant)) / (2 * a)
		korenTwo = (-b - math.Sqrt(discriminant)) / (2 * a)
		if korenOne > korenTwo {
			korenOne, korenTwo = korenTwo, korenOne
		}
		return korenOne, korenTwo
	} else if discriminant == 0 {
		korenOne = -b / (2 * a)
		korenTwo = -b / (2 * a)
		return korenOne, korenTwo
	} else {
		return 0, 0
	}
}
