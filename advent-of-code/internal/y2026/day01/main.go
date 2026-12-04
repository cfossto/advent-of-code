package main

import (
	"fmt"
	"log"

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
	three := helpers.ExtractN(3, ids, helpers.Desc) // This one extracts top 3 int
	answer := findAnswer(three)     // This will be our answer for top 3

	bottomThree := helpers.ExtractN(3, ids, helpers.Asc) //  This one finds bottom 3 int
	b3 := findAnswer(bottomThree)        // This will be our answer for bottom 3 int

	fmt.Println(answer) // We print and we don't judge
	fmt.Println(b3)     // We print.. .. and we don't .. judge ..

}
