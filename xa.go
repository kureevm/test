package main

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	er1 = errors.New("исправь свой ответ, а лучше ложись поспать")
)

func currentDayOfTheWeek() string {
	switch TimeNow().Weekday() {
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
	case 7:
		return "Воскресенье"
	}
	panic("")
}

func dayOrNight() string {
	if TimeNow().Hour() <= 22 && TimeNow().Hour() >= 10 {
		return "День"
	} else {
		return "Ночь"
	}
}
func nextFriday() int {
	switch TimeNow().Weekday() {
	case 1:
		return 4
	case 2:
		return 3
	case 3:
		return 2
	case 4:
		return 1
	case 5:
		return 0
	case 6:
		return 6
	case 7:
		return 5
	}
	panic("")
}
func CheckCurrentDayOfTheWeek(answer string) bool {
	if strings.ToLower(answer) == strings.ToLower(currentDayOfTheWeek()) {
		return true
	}
	return false
}
func CheckNowDayOrNight(answer string) (bool, error) {
	if utf8.RuneCountInString(answer) != 4 {
		return false, er1
	}
	if strings.ToLower(answer) == strings.ToLower(dayOrNight()) {
		return true, nil
	} else {
		return false, nil
	}
}
