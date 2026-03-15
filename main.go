package main

import (
	"fmt"
	"time"
)

func main() {
	var st string
	fmt.Scanln(&st)

	var st1 string
	fmt.Scanln(&st1)

	t, _ := time.Parse("2006-01-02", st)
	t1, _ := time.Parse("2006-01-02", st1)

	year := t.Year()
	year1 := t1.Year()

	fmt.Printf("%d years ago", year-year1)
}
