package main

import (
	"bufio"
	"fmt"
	"os"
)

func main(){

	/*
	m, err := loadAsMatrix("inputs.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Rectangles:", countSquares(m))*/
	points, pointSet := loadAsSparse("inputs.txt")
	k := countSquares2(points, pointSet, true)
	fmt.Println(k)
}



// This is the naive solution and extreme in optimization. R^3 is not ok.
// This is also why you should not sparr against an AI.
// I literally do not condone this solution, but it was the first try.
// Wanted to solve it with matrix operations, failed. Got this sh-t code. Sorry.
func countSquares(matrix [][]int) int {
	numRows := len(matrix)
	if numRows == 0 {
		return 0
	}
	numCols := len(matrix[0])
	total := 0

	for r := 0; r < numRows; r++ {
		for c := 0; c < numCols; c++ {
			if matrix[r][c] == 0 {
				continue // Skip if top-left isn't a tree
			}

			// Try every possible side length d that fits inside the grid
			for d := 1; r+d < numRows && c+d < numCols; d++ {
				if matrix[r][c+d] == 1 && matrix[r+d][c] == 1 && matrix[r+d][c+d] == 1 {
					total++
				}
			}
		}
	}

	return total
}


/*
What I discovered is that the rectangles are not rectangles. They are SQUARES.
That makes a difference.. I tried to find all kinds of rectangles, even uneven ones
which made me find too many rectangles - including squares.

From the assignment we know that in part 1 - the squares are actually equal in length.
A proper square can be:

(1,2)(1,3)
(2,2)(2,3)

That means that "y" (column) always correlate and x varies but is kept per array.
A perfect square then is:

(x2 - x1 == y2 - y1)

However, every route from here will end up in an ugly triple-loop function.
Which I genuinly hate.

So we are trying a thing I wanted from start - a sparse and discrete method.
*/

type Point struct{
	X,Y int
}

func countSquares2(points []Point, pointSet map[Point]struct{}, allowTilted bool) int {
	count := 0

	for i, p1 := range points {
		for j, p2 := range points {
			if i == j {
				continue
			}

			dx := p2.X - p1.X
			dy := p2.Y - p1.Y

			// Part 1: skip tilted edges (where both dx and dy are non-zero)
			if !allowTilted && dx != 0 && dy != 0 {
				continue
			}

			// Rotate (dx, dy) by 90 degrees -> (dy, -dx)
			p3 := Point{X: p1.X + dy, Y: p1.Y - dx}
			p4 := Point{X: p2.X + dy, Y: p2.Y - dx}

			_, hasP3 := pointSet[p3]
			_, hasP4 := pointSet[p4]
			if hasP3 && hasP4 {
				count++
			}
		}
	}

	return count / 4
}


// We need to load it as a proper matrix in order to handle the input size
// and to make proper operations on it. First I wanted to do matrix operations.
// That was the wrong solution. However, for the purpose of coordinate manipulation
// I will keep it as a matrix.
func loadAsMatrix(path string) ([][]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	var matrix [][] int
	scanner := bufio.NewScanner(file)

	for scanner.Scan(){
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		row := make([]int, len(line))
		for c := 0; c < len(line); c++{
			if line[c] == '#' {
				row[c] = 1
			}
		}

		matrix = append(matrix, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return matrix, nil
}

func loadAsSparse(path string) ([]Point, map[Point]struct{}) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		return nil, nil
	}
	defer file.Close()

	var points []Point
	pointSet := make(map[Point]struct{})

	scanner := bufio.NewScanner(file)
	x := 0 // row index
	for scanner.Scan() {
		line := scanner.Text()
		for y, ch := range line {
			if ch == '#' {
				p := Point{X: x, Y: y}
				points = append(points, p)
				pointSet[p] = struct{}{}
			}
		}
		x++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}

	return points, pointSet
}