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


type SortOrder bool
const (
	Asc 	SortOrder = true
	Desc 	SortOrder = false
)

func extractN[K comparable, V cmp.Ordered](n int, m map[K]V, order SortOrder) []K {

	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, func(a, b K) int {
		if order == Asc {
			return cmp.Compare(m[a], m[b])
		}
		return cmp.Compare(m[b], m[a])
	})

	topN := keys[:min(n, len(keys))]
	fmt.Printf("%t %d:\n", order, topN)
	return topN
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
	three := extractN(3,ids, Desc)
	answer := findAnswer(three)

	bottomThree := extractN(3, ids, Asc)
	b3 := findAnswer(bottomThree)

	fmt.Println(answer)
	fmt.Println(b3)
}