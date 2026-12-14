package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()                                              // Текущее время и дата
	timeOfBirth := time.Date(2002, 11, 04, 9, 10, 10, 0, time.UTC) //Время рождения
	diff := now.Sub(timeOfBirth)                                   // Разница между текущим временем и временем рождения
	fmt.Println(diff.Hours())                                      // Вывод разницы в часах
}
