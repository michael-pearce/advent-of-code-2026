package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {

	if len(os.Args) < 2 || (os.Args[1] != "1" && os.Args[1] != "2") {
		fmt.Fprintln(os.Stderr, "usage: go run . <1|2>")
		os.Exit(1)
	}
	part := os.Args[1]

	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	ids := make([]int, 0, len(lines))
	for _, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		ids = append(ids, id)
	}
	fmt.Println("Hello, day 1!")
	fmt.Println("read", len(ids), "ids; first is", ids[0])

	id_counts := map[int]int{}
	for _, id := range ids {
		id_counts[id]++
	}
	keys := slices.Collect(maps.Keys(id_counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(id_counts[b], id_counts[a])
	})

	var chosen []int
	switch part {
	case "1":
		chosen = keys[:3] // 3 most common
	case "2":
		chosen = keys[len(keys)-3:] // 3 least common
	}

	total := 1
	for _, key := range chosen {
		total *= key
	}
	fmt.Println("Total:", total)
}
