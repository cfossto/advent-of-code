package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"slices"

	"github.com/cfossto/advent-of-code/internal/helpers"
)

func main() {
	// We are keeping it clean with one main per day.
	// For now, it makes sense.

	SolutionDay1()
}

func checkInputsInMap(inputs []int, m map[int]int) {
	// Check if inputs exist in the map
	// Add 1 to its value.
	for _, i := range inputs {
		m[i]++
	}
}

// We need these for simplifying and controlling flow error of extractN
// We want to make sure they are scoped well and not arbitrary.

type SortOrder bool

const (
	Asc  SortOrder = true
	Desc SortOrder = false
)

func extractN[K comparable, V cmp.Ordered](n int, m map[K]V, order SortOrder) []K {
	// Takes in n as an argument, which is the n of a list of values.
	// Also takes in the target map where our values are stored and a SortOrder
	// that we use for returning the n amounts of ASC or DESC we want.

	keys := slices.Collect(maps.Keys(m))

	slices.SortFunc(keys, func(a, b K) int {
		if order == Asc {
			return cmp.Compare(m[a], m[b])
		}
		return cmp.Compare(m[b], m[a])
	})

	topN := keys[:min(n, len(keys))]
	fmt.Printf("%t %d:\n", order, topN) // We print and we don't judge.

	return topN
}

func findAnswer(inputs []int) int {
	// In this function we only take in a array of integers and
	// as the assignment says: multiply the N of integers we found in extractN()
	if len(inputs) == 0 {
		return 0
	}
	x := 1

	for _, val := range inputs {
		x *= val
	}
	return x
}

func SolutionDay1() {

	ids := make(map[int]int) // Init map

	inputs, err := helpers.ReadInputsFromFile("input.txt") // inputs.txt is not version controlled
	if err != nil {
		log.Fatal(err)
	}

	// Solution in steps.

	checkInputsInMap(inputs, ids)   // Populates the maps with input ides
	three := extractN(3, ids, Desc) // This one extracts top 3 int
	answer := findAnswer(three)     // This will be our answer for top 3

	bottomThree := extractN(3, ids, Asc) //  This one finds bottom 3 int
	b3 := findAnswer(bottomThree)        // This will be our answer for bottom 3 int

	fmt.Println(answer) // We print and we don't judge
	fmt.Println(b3)     // We print.. .. and we don't .. judge ..

}
