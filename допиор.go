package main

import "strings"

func NumbersToLetters(input string) string {
	input = strings.Replace(input, "0", "ноль", -1)
	input = strings.Replace(input, "1", "один", -1)
	input = strings.Replace(input, "2", "два", -1)
	input = strings.Replace(input, "3", "три", -1)
	input = strings.Replace(input, "4", "четыре", -1)
	input = strings.Replace(input, "5", "пять", -1)
	input = strings.Replace(input, "6", "шесть", -1)
	input = strings.Replace(input, "7", "семь", -1)
	input = strings.Replace(input, "8", "восемь", -1)
	input = strings.Replace(input, "9", "девять", -1)
	input = strings.Replace(input, "+", "плюс", -1)
	input = strings.Replace(input, "-", "минус", -1)
	input = strings.Replace(input, "*", "умножить на", -1)
	input = strings.Replace(input, "/", "разделить на", -1)
	return input
}
