package main

import (
	"fmt"
	"os"
	"strings"
)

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
	fmt.Println("Hello, day 3!")
	fmt.Println("read", len(rows), "rows from", file)

	// build the grid
	type Point struct {
		col int
		row int
	}

	// grid can be sparse, odn't need to track ground
	grid := map[Point]bool{}
	for row, line := range rows {
		for col, char := range line {
			if char == '#' {
				grid[Point{col: col, row: row}] = true
			}
		}
	}

	// start master loop looking for all trees starting top left
	squares := 0
	for i := 0; i < len(rows); i++ {
		for j := 0; j < len(rows[i]); j++ {
			if grid[Point{col: j, row: i}] {
				fmt.Printf("tree found at: {%d, %d}\n", j, i)

				switch part {

				case "1":
					// length of 1 up to n-1 (len(rows) only works if input is square
					for side_len := 1; side_len < len(rows); side_len++ {
						if grid[Point{col: j + side_len, row: i}] && grid[Point{col: j, row: i + side_len}] && grid[Point{col: j + side_len, row: i + side_len}] {
							squares++
							fmt.Printf("square found at: {%d, %d} with side length: %d\n", j, i, side_len)
						}
					}

				case "2":
					// now allow steps in x and y for side length
					for dx := 1; dx < len(rows); dx++ {
						for dy := 0; dy < len(rows); dy++ {
							if grid[Point{col: j + dx, row: i + dy}] && grid[Point{col: j - dy, row: i + dx}] && grid[Point{col: j + dx - dy, row: i + dx + dy}] {
								squares++
								fmt.Printf("square found at: {%d, %d} with side step-length: %d\n", j, i, dx+dy)
							}
						}

					}
				}

			}
		}
	}

	fmt.Println("Total squares found: ", squares)
}
