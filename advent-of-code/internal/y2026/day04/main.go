package main

import (
	"fmt"
	"strings"
)


func main(){

	var totalInstructions int32 = 0;

	//colors := "rgbyov"

	//example1 := "?o?"
	//example2 := "rgbrgbrgbr"
	example3 := "?rv"
	//example4 := "o??v???y"
	//example5 := "??bg?v??"
	example6 := "??b?????"
	example7 := "???"

	// If a string only contains 1 question mark, it is just 1 instruction
	if strings.Count(example3, "?") == 1 {
		totalInstructions += 1
	}

	// If all are question marks, it is just one instruction
	if strings.Count(example7, "?") == len(example7) {
		totalInstructions += 1
	}

	// If all except 1 is a question mark, it is 1 instruction
	if len(strings.ReplaceAll(example6, "?", "")) == 1 {
		totalInstructions +=1
	}


	fmt.Println(totalInstructions)

}