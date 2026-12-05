package helpers

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func ReadLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // Skip empty lines
		}
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func ReadInts(filename string) ([]int, error) {
	lines, err := ReadLines(filename)
	if err != nil {
		return nil, err
	}

	inputs := make([]int, 0, len(lines))
	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", line, err)
		}
		inputs = append(inputs, num)
	}

	return inputs, nil
}

func ReadGrid(filename string) ([][]rune, error) {
	lines, err := ReadLines(filename)
	if err != nil {
		return nil, err
	}

	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	return grid, nil
}


// We need these for simplifying and controlling flow error of extractN
// We want to make sure they are scoped well and not arbitrary.

type SortOrder bool

const (
	Asc  SortOrder = true
	Desc SortOrder = false
)

func ExtractN[K comparable, V cmp.Ordered](n int, m map[K]V, order SortOrder) []K {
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



func dotProduct(a, b []int) int {
	sum := 0
	for c:= 0; c < len(a); c++ {
		sum += a[c] * b[c]
	}
	return sum
}

func countRectangels(k int) int {
	return k*(k-1)/2
}