package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"slices"

	"github.com/cfossto/advent-of-code/internal/helpers"
)

func main(){
	SolutionDay1()
}

func checkInputsInMap(inputs []int, m map[int]int) {
	for _, i := range inputs {
		m[i]++
	}
}

func extractTopThree[K comparable, V cmp.Ordered](m map[K]V) []K {
	keys := slices.Collect(maps.Keys(m))

	slices.SortFunc(keys, func(a, b K) int {
		return cmp.Compare(m[b], m[a])
	})

	top3 := keys[:min(3, len(keys))]
	fmt.Println("Top 3:", top3)
	return top3
}

func findAnswer(inputs []int) int {
	if len(inputs) == 0 {
		return 0
	}
	x := 1

	for _, val := range inputs {
		x *= val
	}
	return x
}


func SolutionDay1(){
	ids := make(map[int]int)

	inputs, err := helpers.ReadInputsFromFile("/Users/christopherfossto/Desktop/advent-of-code/advent-of-code/internal/y2026/day01/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	checkInputsInMap(inputs, ids)
	three := extractTopThree(ids)
	answer := findAnswer(three)

	fmt.Println(answer)
}