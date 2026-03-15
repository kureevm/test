package main

import (
	"testing"
	"slices"
)

func TestMix(t *testing.T) {
	testCases := []struct {
		nums     []int
		expected []int
	}{

		{
			nums:     []int{0, 1},
			expected: []int{0, 1},
		},
		{
			nums:     []int{0, 1, 2, 3, 4, 5},
			expected: []int{0, 3, 1, 4, 2, 5},
		},
		{
			nums:     []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
			expected: []int{0, 5, 1, 6, 2, 7, 3, 8, 4, 9},
		},
	}
	for _, tC := range testCases {
		res := Mix(tC.nums)

		if !slices.Equal(res, tC.expected) {
			t.Fatalf("expected: %v, got: %v", tC.expected, res)
		}
	}
}

func Mix(nums []int) []int{
	s:=[]int
	for i :=0; i<len(nums)/2;i++{
		s=append(s, nums[i])
		s=append(s, nums[i+len(nums)/2])
	}
	return s
	str := "Привет! как дела? что=-". str45 := re.ReplaceAllString(str, "")
}