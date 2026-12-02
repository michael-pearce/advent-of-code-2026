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
	programs := strings.Split(strings.TrimSpace(string(data)), "\n")
	fmt.Println("Hello, day 2!")
	fmt.Println("read", len(programs), "programs from", file)

	// start problems
	const waypoints = "roygbv"
	switch part {
	case "1":

		distances := []int{}

		for _, program := range programs {
			dist := 0
			curr_loc := 0

			for i := 0; i < len(program); i++ {
				char := program[i]
				dist_since_last := 0
				// no while loop in go is crazy, so use for loop with break instead
				for {
					if char != waypoints[(curr_loc)%len(waypoints)] || dist_since_last == 0 {
						curr_loc++
						dist_since_last++
					} else {
						dist += dist_since_last
						break
					}
				}
			}
			distances = append(distances, dist)
		}

		for i, program := range programs {
			fmt.Println(program, "->", distances[i])
		}

	case "2":
		const lapDistance = len(waypoints)
		reverseColorOrder := [...]int{0, 5, 4, 3, 2, 1} // r, v, b, g, y, o
		for _, program := range programs {

			// count occurrences of each color in the program
			colorCounts := map[byte]int{}
			for i := 0; i < len(program); i++ {
				colorCounts[program[i]]++
			}

			// iterate though colors in reverse order and calculate distance by colour
			totalDistance, currentPosition := 0, 0
			for _, nextPosition := range reverseColorOrder {

				// get num occurrences
				occurrences := colorCounts[waypoints[nextPosition]]
				if occurrences == 0 {
					continue
				}

				//calculate dist between colors + add distance for all occurrences of that colour
				steps := nextPosition - currentPosition
				if steps <= 0 {
					steps += lapDistance
				}
				totalDistance += steps + (occurrences-1)*lapDistance
				currentPosition = nextPosition
			}
			fmt.Println(program, "->", totalDistance)
		}
	}
}
