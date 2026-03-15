package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

func main() {
	var st string
	fmt.Scanln(&st)
	t, _ := time.Parse("02.01.2006", st)
	t = t.Add(time.Hour * 24 * 15)

	var name string
	fmt.Scanln(&name)

	var surname string
	fmt.Scanln(&surname)

	var lastName string
	fmt.Scanln(&lastName)

	var money1 float64
	var money2 float64
	var money3 float64

	fmt.Scanln(&money1)
	fmt.Scanln(&money2)
	fmt.Scanln(&money3)
	var mmm float64 = money1 + money2 + money3
	cop := (mmm - math.Floor(mmm)) * 100
	var text string = fmt.Sprintf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\nДата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\nОбщая сумма выплат составит %.0f руб. %.0f коп.\n\nС уважением,\nГл. бух. Иванов А.Е.", surname, name, lastName, t.Format("02.01.2006"), math.Floor(mmm), cop)
	fmt.Println(text)

	intSlice := []int{4, 5, 2, 1, 3, 9, 7, 8, 6}
	fmt.Println(sort.IntsAreSorted(intSlice)) // Проверим, отсортирован ли слайс
	sort.Ints(intSlice)                       // Сама сортировка
	fmt.Println(intSlice)                     // [1 2 3 4 5 6 7 8 9]
}
