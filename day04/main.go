package main

import (
	"fmt"
	"os"
	"strings"
)

// toGrid splits s into rows of n characters each. The last row is
// shorter when len(s) isn't a multiple of n.
func toGrid(s string, n int) []string {
	var grid []string
	for i := 0; i < len(s); i += n {
		end := i + n
		if end > len(s) {
			end = len(s) // last row is short, so stop at the end of s
		}
		grid = append(grid, s[i:end])
	}
	return grid
}

// looks down the columns of a grid and checks
// if all values in a col are either the same char
// or 1 char + all ?s
func solnValid(grid []string) bool {
	for col := 0; col < len(grid[0]); col++ {
		colour := byte('?') // no colour seen yet
		for _, row := range grid {
			if col >= len(row) || row[col] == '?' {
				continue
			}
			if colour != '?' && row[col] != colour {
				return false
			}
			colour = row[col]
		}
	}
	return true
}

func main() {

	// boilerplate reading inputs + command line args
	if len(os.Args) < 2 || (os.Args[1] != "1" && os.Args[1] != "2") {
		fmt.Fprintln(os.Stderr, "usage: go run . <1|2> [file]")
		os.Exit(1)
	}
	part := os.Args[1]
	file := "input.txt"
	if len(os.Args) > 2 {
		file = os.Args[2]
	}
	data, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	fmt.Println("Hello, day 4!")
	fmt.Println("read", len(rows), "rows from", file)

	input := []string{}

	switch part {
	case "1":
		// refactored to this after solving for part 2
		input = rows

	case "2":
		// this is a bit efficient but i'll just reattach all the lines
		one_long_bcode := ""
		for _, row := range rows {
			one_long_bcode += row
		}
		input = append(input, one_long_bcode)
	}

	// solve for min instructions with variable length array of barcodes
	min_instructions := 0
	for _, bcode := range input {
		for k := 1; k <= len(bcode); k++ {
			potential_soln := toGrid(bcode, k)
			if solnValid(potential_soln) {
				min_instructions += k
				fmt.Printf("Minimum instruction size for barcode %s is: %d\n", bcode, k)
				break
			}
		}

	}
	fmt.Printf("Total minimum instructions are: %d\n", min_instructions)

}
