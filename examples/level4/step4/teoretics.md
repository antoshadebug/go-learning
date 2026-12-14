# Полиморфизм

На этом шаге мы продолжим изучать объектно-ориентированное программирование и познакомимся с принципом полиморфизма.
С помощью полиморфизма объекты с разными структурами используют один интерфейс, но ведут себя по разному 
Принцип полиморфизма заложен в интерфейсах - набор методов, которые может реализовывать любой тип. 

```go
package main

import "fmt"

type Animal interface {
    Speak() string
}

type Dog struct {
    Name string
}

func (d *Dog) Speak() string {
    return "Woof!"
}

type Cat struct {
    Name string
}

func (c *Cat) Speak() string {
    return "Meow!"
}

type Cow struct {
    Name string
}

func (c *Cow) Speak() string {
    return "Moo!"
}

func main() {
    animals := []Animal{
        &Dog{"Fido"},
        &Cat{"Fluffy"},
        &Cow{"Betsy"},
    }

    for _, animal := range animals {
        fmt.Println(animal.Speak())
    }
}
```

Мы определяем интерфейс Animal с методом Speak(). Затем — три типа, Dog, Cat и Cow, каждый из которых реализует один и тот же метод Speak() интерфейса Animal, но поведение в этих методах разное. Далее мы создаём слайс со всеми тремя типами, проходим по нему в цикле и вызываем Speak() для каждого элемента. Результатом будут "Woof!", "Meow!" и "Moo!".

Перед нами пример полиморфизма: все три типа реализуют один и тот же интерфейс Animal, но каждый из них ведёт себя по-разному в зависимости от типа. Это делает код более гибким и расширяемым: мы легко можем добавлять новые типы, которые реализуют интерфейс Animal, и использовать их вместо нынешних типов.

Композиция интерфейсов - объединение и создание нового интерфейса. Новый интерфейс наследует их требования и методы 

```go
package main

import "fmt"

// Интерфейс Reader
type Reader interface {
    Read() string
}

// Интерфейс Writer
type Writer interface {
    Write(data string)
}

// Интерфейс ReadWriter объединяет методы Reader и Writer
type ReadWriter interface {
    Reader
    Writer
}

// Структура, которая реализует интерфейс ReadWriter
type TextProcessor struct {
    data string
}

func (tp *TextProcessor) Read() string {
    return tp.data
}

func (tp *TextProcessor) Write(data string) {
    tp.data = data
}

func main() {
    tp := &TextProcessor{}

    // Используем интерфейс ReadWriter
    var rw ReadWriter = tp

    rw.Write("Hello, World!")
    fmt.Println(rw.Read()) // Вывод: Hello, World!
}
```

Интерфейс ReadWriter составляется из интерфейсов Reader и Writer. Структура TextProcessor реализует методы, которые определены в интерфейсе ReadWriter, и может быть использована как ReadWriter. Композиция интерфейсов делает код универсальным и позволяет объектам реализовывать только те методы, которые им нужны.

Композиция интерфейсов будет полезна:

    если вам нужно создать более сложные контракты
    если вы хотите разделить функциональность на мелкие части и сделать код чище и гибче
