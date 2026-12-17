package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// connects a and b both ways
func addEdge(graph map[string]map[string]bool, a, b string) {
	if graph[a] == nil {
		graph[a] = map[string]bool{}
	}
	if graph[b] == nil {
		graph[b] = map[string]bool{}
	}
	graph[a][b] = true
	graph[b][a] = true
}

// "5-7,6,2" means 5 connects to 7, 6 and 2
func parseGraph(rows []string) map[string]map[string]bool {
	graph := map[string]map[string]bool{}
	for _, row := range rows {
		node, neighbors, found := strings.Cut(strings.TrimSpace(row), "-")
		if !found {
			panic("no '-' in line: " + row)
		}
		for n := range strings.SplitSeq(neighbors, ",") {
			addEdge(graph, node, n)
		}
	}
	return graph
}

func corners(graph map[string]map[string]bool) []string {
	var found []string
	for node, neighbors := range graph {
		if len(neighbors) == 2 {
			found = append(found, node)
		}
	}
	slices.Sort(found)
	return found
}

func bfs(graph map[string]map[string]bool, randomCorner string) map[string]int {

	dist := map[string]int{randomCorner: 0}
	queue := []string{randomCorner}

	for len(queue) > 0 {

		currNode := queue[0] // pop first item
		queue = queue[1:]    // shrink queue

		for neighbor := range graph[currNode] {
			if _, ok := dist[neighbor]; !ok {
				dist[neighbor] = dist[currNode] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	return dist
}

func atDistance(dist map[string]int, d int) map[string]bool {
	found := map[string]bool{}
	for node, nodeDist := range dist {
		if nodeDist == d {
			found[node] = true
		}
	}
	return found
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
	fmt.Println("Hello, day 6!")
	fmt.Println("read", len(rows), "rows from", file)

	graph := parseGraph(rows)
	cornerNodes := corners(graph)

	fmt.Println("unique nodes:", len(graph))
	fmt.Println("corners:", cornerNodes)
	if len(cornerNodes) != 4 {
		fmt.Println("warning: expected 4 corners, found", len(cornerNodes))
	}

	switch part {
	case "1":
		start := cornerNodes[0] // pick random corner
		distStart := bfs(graph, start)

		// nearest corner shares a side, opposite corners give the same diagonal
		adjacent := cornerNodes[1]
		for _, c := range cornerNodes[2:] {
			if distStart[c] < distStart[adjacent] {
				adjacent = c
			}
		}
		sideSteps := distStart[adjacent] // side length - 1

		diagOne := atDistance(distStart, sideSteps)
		diagTwo := atDistance(bfs(graph, adjacent), sideSteps)

		var inBoth []string
		for node := range diagOne {
			if diagTwo[node] {
				inBoth = append(inBoth, node)
			}
		}
		fmt.Println("corners used:", start, "and", adjacent, "| side length:", sideSteps+1)
		fmt.Println("in both diagonals:", inBoth)
		if len(inBoth) != 1 {
			fmt.Println("warning: expected exactly 1 node in both diagonals, found", len(inBoth))
		}

	case "2":
		// TODO: part 2
	}
}
