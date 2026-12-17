package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {

	// boilerplate reading inputs + command line args
	if len(os.Args) < 2 || (os.Args[1] != "1" && os.Args[1] != "2") {
		fmt.Fprintln(os.Stderr, "usage: go run . <1|2> [file]")
		os.Exit(1)
	}
	part := os.Args[1]
	file := "test.txt"
	if len(os.Args) > 2 {
		file = os.Args[2]
	}
	data, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	fmt.Println("Hello, day 8!")
	fmt.Println("read", len(rows), "rows from", file)

	_, seed, _ := strings.Cut(rows[0], ": ")
	_, passStartStr, _ := strings.Cut(rows[1], ": ")
	_, passLenStr, _ := strings.Cut(rows[2], ": ")
	passStart, _ := strconv.Atoi(passStartStr)
	passLen, _ := strconv.Atoi(passLenStr)

	switch part {
	case "1":

		prevString := seed
		password := ""
		passStart = 100_000_000_000_060

		for i := 1; i > 0; i++ {
			addedChars := []rune(prevString[i-1 : 2*(i-1)+1])
			slices.Reverse(addedChars)
			currString := prevString + string(addedChars)
			// fmt.Printf("New string after Step %d: %s \n", i, currString)
			// fmt.Printf("Step: %d", i)
			prevString = currString

			if len(currString) >= passStart+passLen {
				password = currString[passStart-1 : passStart-1+passLen]
				break
			}
		}

		fmt.Printf("Your password str is: %s", password)

	case "2":
		// newStart := 100_000_000_000_060 // 100 trillion I believe, kinda kills the iteration
		// need to find some kind of pattern here
	}
}
