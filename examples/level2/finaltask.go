package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

func currentDayOfTheWeek() string {
	numberDay := time.Now().Weekday()
	switch numberDay {
	case 0:
		return "Воскресенье"
	case 1:
		return "Понедельник"
	case 2:
		return "Вторник"
	case 3:
		return "Среда"
	case 4:
		return "Четверг"
	case 5:
		return "Пятница"
	case 6:
		return "Суббота"
	}
	return ""
}

func dayOrNight() string {
	hour := time.Now().Hour()
	if hour >= 10 && hour <= 22 {
		return "День"
	} else {
		return "Ночь"
	}
}

func nextFriday() int {
	var countDay int
	numberDay := int(time.Now().Weekday())
	if numberDay == 6 {
		return 6
	} else if numberDay == 0 {
		return 5
	} else {
		countDay = 5 - numberDay
	}
	return countDay
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	numberDay := int(time.Now().Weekday())
	answer = strings.ToLower(answer)
	switch answer {
	case "понедельник":
		if numberDay == 1 {
			return true
		} else {
			return false
		}
	case "вторник":
		if numberDay == 2 {
			return true
		} else {
			return false
		}
	case "среда":
		if numberDay == 3 {
			return true
		} else {
			return false
		}
	case "четверг":
		if numberDay == 4 {
			return true
		} else {
			return false
		}
	case "пятница":
		if numberDay == 5 {
			return true
		} else {
			return false
		}
	case "суббота":
		if numberDay == 6 {
			return true
		} else {
			return false
		}
	case "воскресенье":
		if numberDay == 0 {
			return true
		} else {
			return false
		}
	}
	return false
}

func CheckNowDayOrNight(answer string) (bool, error) {
	answer = strings.ToLower(answer)
	hour := time.Now().Hour()
	if utf8.RuneCountInString(answer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}
	switch {
	case hour >= 10 && hour <= 22:
		if answer == "день" {
			return true, nil
		} else {
			return false, nil
		}
	case hour < 10 || hour > 22:
		if answer == "ночь" {
			return true, nil
		} else {
			return false, nil
		}
	}
	return false, nil
}

func main() {
	fmt.Println(CheckCurrentDayOfTheWeek("вторник"))
	fmt.Println(CheckCurrentDayOfTheWeek("Вторник"))
	fmt.Println(CheckCurrentDayOfTheWeek("ВтОрНиК"))
	fmt.Println(CheckCurrentDayOfTheWeek("среда"))
	fmt.Println(CheckCurrentDayOfTheWeek("четверг"))
	fmt.Println(CheckCurrentDayOfTheWeek("пятница"))
	fmt.Println(CheckCurrentDayOfTheWeek("суббота"))
	fmt.Println(CheckCurrentDayOfTheWeek("воскресенье"))
	fmt.Println(CheckCurrentDayOfTheWeek("понедельник"))
	fmt.Println(CheckNowDayOrNight("день"))
	fmt.Println(CheckNowDayOrNight("День"))
	fmt.Println(CheckNowDayOrNight("ДеНь"))
	fmt.Println(CheckNowDayOrNight("ночь"))
	fmt.Println(CheckNowDayOrNight("ок"))
	fmt.Println(CheckNowDayOrNight("гидроэлектростанция"))
}
