# конкатенация - склеивание строк

```go 
name := "Hello"
length := len(name)
fmt.Println(length) // Вывод: 5

world := "world!"
newName := name + ", " + world // Производим конкатенацию строк два раза 
newLength := len(newName)
fmt.Println(newLength)  // Output: 13
fmt.Println(newName)    // Output: Hello, world!
``` 

# интерполяция - встраивание переменных и выражений. это лучше чем конкатенация 

```go
world := "world!"
newName := fmt.Sprintf("%s, %s", name, world) // Производим интерполяцию строк
newLength := len(newName)
fmt.Println(newLength)  // Output: 13
fmt.Println(newName)    // Output: Hello, world!
```


# кодировки 
```go
name := "Yandex"
firstLetter := name[0] // Получаем первый байт строки (символ "Y")
fmt.Println(firstLetter) // Вывод: 89 (код символа "Y" в таблице Unicode)
```

# Преобразование строк в байты не всегда приводит к нужному ответу. Давайте попробуем преобразовать текст на китайском языке:

```go
name := "異體字"
firstLetter := name[0] // с помощью [0] берём первый элемент
fmt.Println(firstLetter) // Вывод: 231
fmt.Println(string(firstLetter)) // Вывод: ç
```
# Увы, преобразовать иероглифы не удалось. Дело в том, что тип данных byte может содержать в себе значения от 0 до 255, 
# у многих символов в таблице Unicode цифровое значение больше. Чтобы избежать неверных преобразований, используем тип данных rune.


# Адаптируем наш предыдущий код под руны:

```go
name := "異體字"
firstLetter := []rune(name)[0] // конвертируем строку в упорядоченный набор рун
// И с помощью [0] забираем первый элемент
fmt.Println(firstLetter) // Вывод: 30064
fmt.Println(string(firstLetter)) // Вывод: 異
```
# Рассмотрим ещё несколько функций, которые работают со строками.
# Очень полезной будет функция utf8.RuneCountInString, которую вы использовали в предыдущей финальной задаче. В отличии от функции len() 
# она выводит не количество байт в строке (что, как мы поняли, не всегда совпадает с количеством символов), а именно количество рун:

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	name := "你好 Андрей"
	fmt.Println(utf8.RuneCountInString(name)) // Вывод: 9 (9 символов, включая пробел)
	fmt.Println(len(name))                    // Вывод: 19 (количество байтов, далеко от нужного нам значения длины строки)
}
```

# strings.ToLower преобразовывает строки в нижний регистр. Это полезно, если вам нужно сравнить две строки без учёта регистра:
```go
package main

import (
    "fmt"
    "strings"
)

func main() {
    name := "АнДРей"
    lower := strings.ToLower(name)
    fmt.Println(lower) // Вывод: андрей
}
```
# Вы уже использовали эту функцию в задачах. А чтобы привести символы в верхний регистр, используется аналогичная функция strings.ToUpper.


# strings.Join объединяет строки в одну строку с указанным разделителем:
```go
package main

import (
    "fmt"
    "strings"
)

func main() {
    words := []string{"Это", "несколько", "слов"}
    joined := strings.Join(words, " ")
    fmt.Println(joined) // Вывод: Это несколько слов
}
```

# Напоследок напишем фразу «Я ЛЮБЛЮ GO» с использованием функции strings.Replace, которая заменяет часть строки:
```go
package main

import (
    "fmt"
    "strings"
)

func main() {
    text := "Я ЛЮБЛЮ Golang"
    fmt.Println(strings.Replace(text, "Golang", "GO", -1)) // Заменяем все вхождения подстроки Golang на GO
    // Вывод: Я ЛЮБЛЮ GO
}
```