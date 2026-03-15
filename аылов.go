package main

import "fmt"

func main() {
	var place_1, place_2, place_3, place_4, place_5 string
	place_1, place_2, place_3, place_4, place_5 = "-", "-", "-", "-", "-"
	n := 5
	for {
		var input string
		fmt.Scan(&input)

		switch input {
		case "конец":
			fmt.Println("1.", place_1)
			fmt.Println("2.", place_2)
			fmt.Println("3.", place_3)
			fmt.Println("4.", place_4)
			fmt.Println("5.", place_5)
			return
		case "количество":
			fmt.Println("Осталось свободных мест:", n)
			fmt.Println("Всего человек в очереди:", 5-n)
		case "очередь":
			fmt.Println("1.", place_1)
			fmt.Println("2.", place_2)
			fmt.Println("3.", place_3)
			fmt.Println("4.", place_4)
			fmt.Println("5.", place_5)
		default:
			var place int
			fmt.Scan(&place)
			if place < 1 || place > 5 {
				fmt.Println(fmt.Sprintf("Запись на место номер %d невозможна: некорректный ввод", place))
				continue
			}
			if n == 0 {
				fmt.Println(fmt.Sprintf("Запись на место номер %d невозможна: очередь переполнена", place))
				continue
			}
			switch place {
			case 1:
				if place_1 != "-" {
					fmt.Println("Запись на место номер 1 невозможна: место уже занято")
					continue
				}
				place_1 = input
			case 2:
				if place_2 != "-" {
					fmt.Println("Запись на место номер 2 невозможна: место уже занято")
					continue
				}
				place_2 = input
			case 3:
				if place_3 != "-" {
					fmt.Println("Запись на место номер 3 невозможна: место уже занято")
					continue
				}
				place_3 = input
			case 4:
				if place_4 != "-" {
					fmt.Println("Запись на место номер 4 невозможна: место уже занято")
					continue
				}
				place_4 = input
			case 5:
				if place_5 != "-" {
					fmt.Println("Запись на место номер 5 невозможна: место уже занято")
					continue
				}
				place_5 = input
			}
			n--

		}

	}
}
