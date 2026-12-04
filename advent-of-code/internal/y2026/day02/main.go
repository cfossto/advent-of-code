package main

import (
	"strings"

	"github.com/cfossto/advent-of-code/internal/helpers"
)

func main(){

	 r, _ := helpers.ReadLines("input.txt")
	Solve(strings.Join(r,""))

}

var colorIndex = [256]int {
	'r':0,
	'o':1,
	'y':2,
	'g':3,
	'b':4,
	'v':5,
}

func stepDistance(curr, next int) int {
	d := (next-curr +6) % 6
	if d == 0 {
		return 6
	}
	return d
}

func Solve(r string){

	answer := 0
	curr := 0
	for i := 0; i < len(r); i++ {
		next := colorIndex[r[i]]
		answer += stepDistance(curr,next)
		curr = next
	}

	println(answer)
}