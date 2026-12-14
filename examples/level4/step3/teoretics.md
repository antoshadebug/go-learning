# Объектно-ориентированное программирование и Go
А теперь попробуем написать на Go в стиле ООП:
```go
package main

import "fmt"

type Cat struct {
    Name string
}

// Конструктор. Функция, которая создаёт экземпляр нашего объекта
func NewCat(name string) Cat {
    return Cat{Name: name}
}

// Метод Meow() — то есть «мяукать»
func (c Cat) Meow() {
    fmt.Printf("%s мяукнул(а)!\n", c.Name)
}

func main() {
    myCat := NewCat("Барсик")
    myCat.Meow()
```

В Go конструктор — это обычная функция в пакете, которая возвращает экземпляр структуры. Для конструкторов в Go не предусмотрено никакого специального синтаксиса. Обычно ей дают имя в формате «NewИмяСтруктуры»:

```go
package main

import "fmt"

type Person struct {
	Name       string
	MiddleName string
	Age        int
}

// Конструктор в Go обычно возвращает новый экземпляр структуры
func NewPerson(name, middleName string) (*Person, error) {
	if name == "" {
		return nil, fmt.Errorf("имя не может быть пустым")
	}

	if middleName == "" {
		middleName = "Отчество отсутствует"
	}

	return &Person{Name: name, MiddleName: middleName, Age: 40}, nil
}

func main() {
	// Используем конструктор
	person, err := NewPerson("Alice", "")
	if err != nil {
		panic(err)
	}

	fmt.Printf("Имя: %s, Возраст: %d\n", person.Name, person.Age)
}
```

На этом примере мы видим, что поле Name должно передаваться всегда, в ином случае возникнет ошибка. Поле MiddleName передаётся в конструктор, но, если строка пустая, она заполняется значением по умолчанию: Отчество отсутствует. А у поля Age значение по умолчанию — 40.

Так чем же полезны конструкторы?

    Гарантия инициализации. Конструкторы обеспечивают правильную инициализацию объектов и тем самым помогают избежать ошибки из-за неопределённых значений полей
    Документация. Конструкторы документируют, какие параметры ожидаются для инициализации объекта
    Использование значений по умолчанию. Конструкторы предоставляют для полей значения по умолчанию. Это помогает проще создавать объекты с частичной инициализацией

В объектно-ориентированном программировании классы — это абстракции реальных объектов. Классы определяют их свойства и методы и игнорируют ненужные детали.

Агрегация в Go происходит, когда структура включает в себя другую структуру как своё поле. Методы и поля внутренней структуры могут использоваться только через экземпляр этой структуры внутри внешней структуры:
```go
package main

import "fmt"

type Engine struct {
    Model string
}

type Car struct {
    Make   string
    Engine Engine
}

func main() {
    engine := Engine{Model: "V6"}
    car := Car{Make: "Toyota", Engine: engine}

    fmt.Printf("Car Make: %s\n", car.Make)
    fmt.Printf("Engine Model: %s\n", car.Engine.Model)
}
```

Композиция в Go происходит, когда одна структура встраивается в другую. При этом имя структуры внутри внешней не указывается явно. Методы и поля внутренней структуры доступны напрямую через внешнюю:
```go
package main

import "fmt"

type Engine struct {
    Model string
}

type Car struct {
    Make string
    Engine // Встраивание структуры
}

func main() {
    car := Car{Make: "Ford", Engine: Engine{Model: "V8"}}

    fmt.Printf("Car Make: %s\n", car.Make)
    fmt.Printf("Engine Model: %s\n", car.Model) // Мы можем обращаться к Engine как к полю Car
}
```

