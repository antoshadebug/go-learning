Go предоставляет разработчикам инструментарий для работы с ошибками. Благодаря ему ошибки можно легко выявлять, исправлять и предохранять код от их повторного появления.

Когда в коде на Go случается ошибка, функция обычно возвращает значение типа error в качестве результата. Но просто вернуть ошибку мало, нам нужно её грамотно обработать.

Обработку ошибок в Go обеспечивает конструкция if err != nil. Она проверяет код на ошибки после выполнения функции и позволяет предпринять нужные действия, если что-то пошло не так. Как вы понимаете, это обычное условие, которое проверяет значение err. Если оно равно nil — значит, ошибок во время выполнения функции не было, а если нет, то в err будет храниться конкретная ошибка

Предположим, у нас есть функция divide, которая принимает два аргумента и возвращает результат деления первого на второй. Если второй аргумент равен нулю, функция должна вернуть ошибку:
```go
package main

import "errors"

// Функция, которая вторым аргументом возвращает ошибку
func divide(a, b float64) (float64, error) {
    if b == 0 {
		// Возврат ошибки вторым значением
		return 0, errors.New("division by zero")
    }
	
	// Возврат nil вторым значением, если ошибка не произошла
    return a / b, nil
}
```
Если второй аргумент равен нулю, функция возвращает ошибку с сообщением "division by zero" (как мы знаем, на ноль делить нельзя). Ошибку принято возвращать из функции последней, в нашем случае — после float64 результата деления. Затем мы можем обработать её с помощью конструкции if err != nil:
```go
func main() {
    result, err := divide(10, 0)
    if err != nil { // Проверка, что err не равно nil (в функции divide произошла ошибка)
        fmt.Println("Ошибка:", err)
        return
    }
    fmt.Println("Результат:", result)
}
```
Так как второй аргумент равен нулю, функция divide вернёт ошибку, которая будет обработана в блоке if err != nil. На экране появится сообщение: «Ошибка: division by zero».

В Go есть стандартный пакет errors, который позволяет создавать новые ошибки с помощью функции New():
```go
package main

import "errors"

func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```
Удобнее выносить ошибки как константы. Их будет проще использовать в коде, а вы избежите опечаток:
```go
package main

import "errors"

var (
    ErrDivisionByZero = errors.New("division by zero")
)

func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, ErrDivisionByZero
    }
    return a / b, nil
}
```
В этом примере мы вынесли ошибку "division by zero" как константу ErrDivisionByZero и используем её в функции divide.

Вызвать панику можно с помощью команды panic() и добавить внутрь текст ошибки:
```go
package main

import "fmt"

func main() {
    fmt.Println("Начало")
    panic("Что-то пошло не так")
    fmt.Println("Конец")
}
```
Запустите этот код у себя на компьютере и посмотрите на результат.

Паники могут происходить без явного вызова программистом. Такое может случиться, например, если мы попробуем поделить число на ноль:
```go
package main

import "fmt"

func main() {
    a, b := 10, 0
    c := a / b
    fmt.Println(c)
}
```
Допустим, у нас есть функция createFile(), которая создаёт новый файл и записывает в него какие-то данные. Без defer код может выглядеть так:
```go
package main

import "os"

func createFile(filename string, data []byte) error {
    f, err := os.Create(filename) // Создание файла с помощью покета os
    if err != nil {
        return err
    }

    _, err = f.Write(data) // Запись данных в файл
    if err != nil {
        f.Close()
        return err
    }

    err = f.Close() // Закрытие файла
    if err != nil {
        return err
    }

    return nil
}
```
Чтобы избежать этих проблем, мы можем закрыть файл с помощью отложенного вызова. Функция, которая должна быть выполнена отложенно, указывается с помощью ключевого слова defer:
```go
package main

import "fmt"

func main() {
    defer fmt.Println("World") // Отложенный вызов функции вывода в консоль
    fmt.Println("Hello")
}
```
Теперь, когда мы знаем, как использовать defer, давайте перепишем наш код так, чтобы избавиться от описанных проблем:
```go
package main

import "os"

func createFile(filename string, data []byte) error {
    f, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer f.Close() // Отложенный вызов функции закрытия файла

    _, err = f.Write(data)
    if err != nil {
        return err
    }

    return nil
}
```
Если в программе не было паники, функция recover() возвращает nil:
```go
package main

import "fmt"

func exampleFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	// Какой-то код, в котором может возникнуть паника
}
```
Здесь мы используем отложенный вызов функции с помощью defer. Если внутри нашей функции возникает паника, функция recover() перехватывает её и выводит сообщение об ошибке.
```go
package main

import "fmt"

func main() {
    fmt.Println("Start")
    defer func() { // Отложенный вызов recover()
        if r := recover(); r != nil { // Проверка, что recover() != nil (паника отловлена)
            fmt.Println("Recovered from panic:", r)
        }
    }()

    panic("Something went wrong") // Намеренный вызов паники
    fmt.Println("End")
}
```
Рассмотрим работу с документацией на примере пакета fmt. Найдём раздел со стандартной библиотекой Go, а в нём — документацию к стандартной библиотеке fmt.
Давайте найдём функцию Sprintf. В документации вы можете увидеть сигнатуру функции: func Sprintf(format string, a ...any) string

Её описание: Sprintf formats according to a format specifier and returns the resulting string.

Пример работы этой функции:
```go
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	const name, age = "Kim", 22
	s := fmt.Sprintf("%s is %d years old.\n", name, age)

	io.WriteString(os.Stdout, s) // Ignoring error for simplicity.

}
```
Перейдём к функции Scan. Вот её сигнатура: func Scan(a ...any) (n int, err error)

Первым аргументом она возвращает количество считанных переменных, а вторым — ошибку. Да, функции из пакетов также могут возвращать ошибки. Их нужно обрабатывать точно так же, как и уже знакомые вам:
```go
package main

import "fmt"

func main() {
	var age int
	_, err := fmt.Scan(&age) // Получаем ошибку
	if err != nil { // Проверяем, произошла ли в функции Scan ошибка
		fmt.Println("Ошибка ввода: необходимо целое число")
		return
    }
	
	fmt.Println(fmt.Sprintf("Вам: %d", age))
	
}
```
В программе из примера можно ещё лучше проверить пользовательский ввод: например, удостовериться, что введено целое число больше 0 и меньше 150 (будем считать, что людей старше 150 лет за время работы нашей программы не появится):
```go
package main

import "fmt"

func main() {
	var age int
	_, err := fmt.Scan(&age) // Получаем ошибку
	if err != nil { // Проверяем, произошла ли в функции Scan ошибка
		fmt.Println("Ошибка ввода: необходимо целое число")
		return
    }
	
	if age <= 0 || age >= 150 {
		fmt.Println("Ошибка ввода: возраст должен быть больше 0 и меньше 150")
		return
    }
	
	fmt.Println(fmt.Sprintf("Вам: %d", age))
	
}
```