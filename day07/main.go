package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Row struct {
	name   string
	coords []int
	offset []int
	refs   []string
}

func strToInt(val string) int {
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		panic(err)
	}
	return n
}

func parseRow(line string) []Row {
	names := namesRe.FindAllString(line, -1)
	r := Row{name: names[0], refs: names[1:]}

	if m := atRe.FindStringSubmatch(line); m != nil {
		r.coords = []int{strToInt(m[1]), strToInt(m[2])}
		return []Row{r}
	}
	if m := offsetRe.FindStringSubmatch(line); m != nil {
		r.offset = []int{strToInt(m[1]), strToInt(m[2])}
		return []Row{r}
	}
	// wtf is this case
	fmt.Print(line + "\n")
	return []Row{r}
}

// assumes we only read it one way now, should we try something else?
func createSteps(item Row, items map[string]Row, stack []Row) []Row {

	// if node is a root node, it already exists in items and we just return the stack
	if len(item.coords) == 2 {
		return stack
	}

	// if node is an offset node, we add a step to the step and recurse
	if len(item.offset) == 2 && len(item.refs) == 1 {
		stack = append(stack, item)
		return createSteps(items[item.refs[0]], items, stack)
	}

	// if node is between node, we add it to stack, then recurse twice starting with leftmost ref
	if len(item.refs) == 2 {
		stack = append(stack, item)
		newStack := createSteps(items[item.refs[0]], items, stack)
		return createSteps(items[item.refs[1]], items, newStack)
	}

	panic("You're looking for an item that can't be found in items")
}

func solveSteps(items map[string]Row, stack []Row) map[string]Row {

	for _, item := range slices.Backward(stack) {

		fmt.Printf("Calculating coords for point %s \n", item.name)

		// if node is an offset node
		if len(item.offset) == 2 && len(item.refs) == 1 {
			ref := items[item.refs[0]].coords
			x := items[item.name]
			x.coords = []int{ref[0] + item.offset[0], ref[1] + item.offset[1]}
			items[item.name] = x
		}

		// if node is between node
		if len(item.refs) == 2 {
			ref1 := items[item.refs[0]].coords
			ref2 := items[item.refs[1]].coords
			x := items[item.name]
			x.coords = []int{(ref1[0] + ref2[0]) / 2, (ref1[1] + ref2[1]) / 2}
			items[item.name] = x
		}
	}
	return items
}

var (
	namesRe  = regexp.MustCompile(`[A-Z]+`) // first uppercase char is the label
	atRe     = regexp.MustCompile(`at (-?\d+),(-?\d+)`)
	offsetRe = regexp.MustCompile(`([+-]\d+),([+-]\d+) from`)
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
	fmt.Println("Hello, day 7!")
	fmt.Println("read", len(rows), "rows from", file)

	items := map[string]Row{}
	for _, line := range rows {
		r := parseRow(line)
		for _, item := range r {
			items[item.name] = item
		}
	}
	fmt.Println("parsed", len(items), "items")

	start := ""

	switch part {

	case "1":
		start = "SHOVEL"
		stack := []Row{}
		startItem := items[start]
		stepsToSolve := createSteps(startItem, items, stack)
		solvedItems := solveSteps(items, stepsToSolve)
		fmt.Printf("shovel is at (%d, %d) \n", solvedItems[startItem.name].coords[0], solvedItems[startItem.name].coords[1])

	case "2":
		start = "X"
	}

}
