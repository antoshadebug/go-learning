Мы уже выяснили, что использовать переменные, которые заданы в других функциях, нельзя. Поэтому когда нам нужен сам результат вычислений, а не его вывод в консоль, мы используем возврат значений. Это делается с помощью ключевого слова return. В сигнатуре функции мы обозначаем, какого типа значения должна вернуть функция:
```go
package main

import (
	"fmt"
	"math"
)

func findDiscriminant(a, b, c float64) float64 {
	discriminant := math.Pow(b, 2) - 4.0*a*c

	// Возвращаем значения вычисления из findDiscriminant типа float64
	return discriminant
} // Вычисление дискриминанта

func main() {
	// В этом случае Println внутри себя вызовет функцию и выведет в консоль результат её выполнения
	fmt.Println(findDiscriminant(1, -3.0, 2))
	fmt.Println(findDiscriminant(1, 4.0, 2))
}
```
Go позволяет возвращать сразу несколько значений из функции.
Допустим, вы захотели написать функцию деления, в которой нужно вернуть отдельно целую часть и остаток. Для этого укажите типы значений, которые вы хотите получить:
```go
func divide(a, b int) (int, int) {
	// Вычисление целой части с помощью деления двух целых чисел
	integer := a / b
	// Вычисление остатка от деления
	reminder := a % b

	// Возвращаем несколько значений
	return integer, reminder
}
```
Как видите, достаточно передать в return обе переменные в том порядке, в котором вы хотите их вернуть.
Вот ещё один пример функции с несколькими параметрами и несколькими возвращаемыми значениями:
```go 
func calculateAreaAndPerimeter(length, width float64) (float64, float64) {
	area := length * width
	perimeter := 2 * (length + width)
	return area, perimeter
}
``` 
Эта функция принимает два параметра, length и width, оба типа float64. Затем она вычисляет площадь и периметр прямоугольника, используя эти значения, и возвращает оба в переменные типа float64.
Чтобы вызвать функцию calculateRectangleAreaAndPerimeter и получить оба возвращаемых значения, нам нужен такой код:
```go
func main() {
	area, perimeter := calculateAreaAndPerimeter(10.0, 5.0)

	fmt.Println("Площадь:", area)
	fmt.Println("Периметр:", perimeter)
}
```
На экране мы увидим:

Площадь: 50
Периметр: 30

Здесь мы присвоили два возвращаемых из функции значения переменным area и perimeter. Далее мы можем использовать их по мере необходимости — например, вывести в консоль.

Функции с несколькими параметрами и возвращаемыми значениями помогут сделать код более модульным, лёгким для чтения и поддержки. Однако писать функции с более чем четырьмя возвращаемыми значениями не стоит. Если их в нашей программе больше, значит, функцию стоит переписать или разбить на несколько мелких функций. Хотя изредка случаются ситуации, когда вернуть больше четырёх значений необходимо.

Рассмотрим пример:
```go
func calculateAreaAndPerimeterAndDiagonalAndRadiusCircleCircumscribedAroundRectangle(length, width float64) (float64, float64, float64, float64) {
	area := length * width
	perimeter := 2 * (length + width)
	diagonal := math.Sqrt(math.Pow(length, 2) + math.Pow(width, 2))
	radius := diagonal / 2
	return area, perimeter, diagonal, radius
} 
```
Мы попробовали создать функцию, которая вычисляет площадь, периметр, диагональ прямоугольника и радиус описанной вокруг него окружности. А теперь давайте попробуем структурировать код, разбив его на несколько функций:
```go
func calculateArea(length, width float64) float64 {
	return length * width
}

func calculatePerimeter(length, width float64) float64 {
	return 2 * (length + width)
}

func calculateDiagonal(length, width float64) float64 {
	return math.Sqrt(math.Pow(length, 2) + math.Pow(width, 2))
}

func calculateRadiusCircleCircumscribedAroundRectangle(length, width float64) float64 {
	return calculateDiagonal(length, width) / 2
}

func main() {
	fmt.Println(calculateArea(10.0, 5.0))
	fmt.Println(calculatePerimeter(10.0, 5.0))
	fmt.Println(calculateDiagonal(10.0, 5.0))
	fmt.Println(calculateRadiusCircleCircumscribedAroundRectangle(10.0, 5.0))
}

func factorial(n int) int {
	// Крайний случай
	if n == 0 {
		return 1
	}

	// Вызов функции с текущим значением, умноженным на результат (n - 1)
	return n * factorial(n-1)
}

func fib(n int) int {
	// Крайний случай, так как при f(1) и далее мы не сможем посчитать обе следующих итерации
	if n < 2 {
		return n
	}

	return fib(n-1) + fib(n-2)
}

func main() {
	result := factorial(5)
	fmt.Println(result)
	fmt.Println(fib(6)) // Вывод: 8
}
```