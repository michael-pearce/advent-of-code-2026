package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type button struct {
	name string
	op   func(string) string
}

func strToInt(val string) int {
	str, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		panic(err)
	}
	return str
}

func appendVal(currVal string, buttonVal string) string {
	if currVal == "0" {
		return buttonVal
	} else {
		return currVal + buttonVal
	}
}

func multiply(currVal string, buttonVal string) string {
	intVal := strToInt(currVal) * strToInt(buttonVal)
	return strconv.Itoa(intVal)
}

func divide(currVal string, buttonVal string) string {
	// this works cause / is integer division in go, and with positive ints it'll always round down
	intVal := strToInt(currVal) / strToInt(buttonVal)
	return strconv.Itoa(intVal)
}

func replace(currVal string, buttonLeft string, buttonRight string) string {
	// gotta do some type magic here
	byteArr := []byte(currVal)
	buttLeft := byte(buttonLeft[0]) // assumes inputs are always 1 char. easier to keep all inputs to these funcs strings
	buttRight := byte(buttonRight[0])

	for i := range byteArr {
		if byteArr[i] == buttLeft {
			byteArr[i] = buttRight
		}
	}
	return string(byteArr)
}

func octal(currVal string) string {
	// gotta explicitly cast to int64 for the strconv.FormatInt func
	return strconv.FormatInt(int64((strToInt(currVal))), 8)
}

func backspace(currVal string) string {
	// tried TrimRight but this could take nums with duplicates down e.g. "99" --> "" which is not intended
	if len(currVal) == 1 {
		return "0"
	} else {
		return currVal[:len(currVal)-1]
	}
}

func digitLimiter(currVal string, proposedVal string) string {
	if len(proposedVal) > 4 {
		return currVal
	}
	return proposedVal
}

func parseButtons(line string) []button {
	var buttons []button

	for tok := range strings.FieldsSeq(line) {
		s := strings.Trim(tok, "[]")
		var op func(string) string

		switch {
		case s == "oct":
			op = octal
		case s == "bksp":
			op = backspace
		case strings.Contains(s, "->"):
			left, right, _ := strings.Cut(s, "->")
			op = func(cur string) string { return replace(cur, left, right) }
		case strings.HasPrefix(s, "*"):
			n := strings.TrimPrefix(s, "*")
			op = func(cur string) string { return multiply(cur, n) }
		case strings.HasPrefix(s, "/"):
			n := strings.TrimPrefix(s, "/")
			op = func(cur string) string { return divide(cur, n) }
		default:
			// anything left must be a plain number, if it's not a num, then we gotta fail cause we saw something else
			if _, err := strconv.Atoi(s); err == nil {
				op = func(cur string) string { return appendVal(cur, s) }
			} else {
				panic("unknown button: " + tok)
			}
		}

		// wrap every op in the digit limiter, so we either return the same starting val or the new 4 digit or less val
		raw := op
		op = func(cur string) string { return digitLimiter(cur, raw(cur)) }

		buttons = append(buttons, button{name: tok, op: op})
	}
	return buttons
}

func applyButtons(startVals []string, buttons []button) []string {
	endVals := []string{}
	for i := range startVals {
		for j := range buttons {
			endVals = append(endVals, buttons[j].op(startVals[i]))
		}
	}
	return endVals
}

func arrayToSet(vals []string) []string {
	// sort + compact create effect of a set basically
	slices.Sort(vals)
	return slices.Compact(vals)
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
	fmt.Println("Hello, day 5!")

	// parse each row into its buttons, in case we get multi-row input
	var buttonRows [][]button
	for _, row := range rows {
		buttonRows = append(buttonRows, parseButtons(row))
	}
	fmt.Println("parsed", len(buttonRows), "rows; first row has", len(buttonRows[0]), "buttons")

	allSeenNumbs := []string{"0"}

	switch part {
	case "1":

		// this is brute force, apply 3 rounds of all button combos then take unique nums leftover
		first := applyButtons(allSeenNumbs, buttonRows[0])
		second := applyButtons(first, buttonRows[0])
		third := applyButtons(second, buttonRows[0])
		allSeenNumbs = arrayToSet(slices.Concat(first, second, third))

	case "2":

		// this is a while loop, still hate this lol
		for {
			layerOutput := applyButtons(allSeenNumbs, buttonRows[0])
			newSeenNumbs := arrayToSet(slices.Concat(allSeenNumbs, layerOutput))
			// insight here is that we stop once a new set of button presses produces no new numbers
			if slices.Equal(newSeenNumbs, allSeenNumbs) {
				fmt.Printf("No new numbers reached after this round of presses: %d\n", i)
				break
			} else {
				allSeenNumbs = newSeenNumbs
			}
		}
	}

	total := 0
	for _, n := range allSeenNumbs {
		total += strToInt(n)
	}

	fmt.Printf("Sum of unique nums reachable is: %d\n", total)
}
