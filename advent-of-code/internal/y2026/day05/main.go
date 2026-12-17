package main

import (
	"fmt"
	"slices"
)

func main() {
	t := 0

	var n []int
	pressA(&n, t)      // n is [0]
	pressA(&n, 123)    // n is [0 1 2 3]
	starA(&n, 11)      // 123 * 11 = 1353 -> n is [1 3 5 3]
	pressAB(3, 5, n)   // replaces 3 with 5 -> n is [1 5 5 5]

	fmt.Println(n)     // Output: [1 5 5 5]
}

// Helper to split an integer into a slice of individual digits
func toDigits(num int) []int {
	if num == 0 {
		return []int{0}
	}
	var digits []int
	for num > 0 {
		digits = append(digits, num%10)
		num /= 10
	}
	slices.Reverse(digits) // Digits were extracted backwards, so reverse them
	return digits
}

func pressA(s *[]int, A int) {
	*s = append(*s, toDigits(A)...)
}

func starA(s *[]int, A int) {
	if len(*s) < 1 {
		return
	}
	res := 0
	for _, num := range *s {
		res = res*10 + num
	}
	*s = toDigits(res * A)
}

func pressAB(current int, replacable int, l []int) {
	for i, v := range l {
		if v == current {
			l[i] = replacable
		}
	}
}

func pressBKSP(s *[]int) {
	if len(*s) > 0 {
		*s = (*s)[:len(*s)-1]
	}
}