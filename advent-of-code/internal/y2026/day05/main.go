package main

import (
	"fmt"
	"math"
	"slices"
)

func main() {

	var n []int

	pressA(&n, 9)
	starA(&n, 9)
	pressAB(1,9, n)
	fmt.Println(n)
}

func fromDigits(digits []int) int {
	res := 0
	for _, d := range digits {
		res = res*10 + d
	}
	return res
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

func digitToOctal(s *[]int) {
	num := fromDigits(*s)
	if num == 0 {
		*s = []int{0}
		return
	}

	var octalDigits []int
	for num > 0 {
		octalDigits = append(octalDigits, num%8)
		num /= 8
	}
	slices.Reverse(octalDigits)
	*s = octalDigits
}

func pressA(s *[]int, A int) {
	*s = append(*s, toDigits(A)...)
}

func starA(s *[]int, A int) {
	if len(*s) == 0 {
		return
	}
	*s = toDigits(fromDigits(*s) * A)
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

func pressDivide(s *[]int, i int) {
	n := fromDigits(*s)
	factor := n / i
	n = int(math.Floor(float64(factor)))
	*s = toDigits(n)

}

