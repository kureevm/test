package main

import (
	"fmt"
	"math"
)

func main() {
	var fruits [3]string = [3]string{"apple", "banana", "pear"}
	fmt.Println(fruits)
	candies := [5]string{"apple", "banana", "pear", "apple", ""}
	fmt.Println(candies)
}

func FiveSteps(array [5]int) [5]int {
	new_array := [5]int{}
	for i := 0; i < len(array); i++ {
		new_array[4-i] = array[i]
	}
	return new_array
}
func ThirdElementInArray(array [6]int) int {
	return array[2]
}
func FindMaxMinInArray(array [10]int) (int, int) {
	min := math.MaxInt
	max := math.MinInt
	for _, value := range array {
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	return max, min
}

func SumOfArray(array [6]int) int {
	var s int = 0
	for _, value := range array {
		s += value
	}
	return s
}
func PrettyArrayOutput(array [9]string) {
	for i := 1; i <= 9; i++ {
		if i < 8 {
			fmt.Println(i, " я уже сделал: ", array[i])
		} else {
			fmt.Println(i, " не успел сделать: ", array[i])
		}
	}
}
