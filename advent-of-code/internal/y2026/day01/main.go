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

func extractTopN[K comparable, V cmp.Ordered](n int, m map[K]V) []K {
	keys := slices.Collect(maps.Keys(m))

	slices.SortFunc(keys, func(a, b K) int {
		return cmp.Compare(m[b], m[a])
	})

	topN := keys[:min(n, len(keys))]
	fmt.Printf("Top %d:\n", topN)
	return topN
}

func extractBottomN[K comparable, V cmp.Ordered](n int, m map[K]V) []K{
	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func (a, b K) int {
		return -cmp.Compare(m[b], m[a])
	})

	bN := keys[:min(n, len(keys))]
	fmt.Printf("Bottom %d:\n", bN)
	return bN
}

func findTop3Answer(inputs []int) int {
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
	three := extractTopN(3,ids)
	answer := findTop3Answer(three)

	bb3 := extractBottomN(3, ids)
	b3 := findTop3Answer(bb3)

	fmt.Println(answer)
	fmt.Println(b3)
}