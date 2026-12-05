package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"strconv"
	"strings"
)

type Button struct {
	Op   string
	Arg  int64
	From string
	To   string
}

func main() {

	input, err := utils.ReadString(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}

	part1, err := partOne(input)
	if err != nil {
		log.Fatal(err)
	}

	part2, err := partTwo(input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("PartOne:", part1)
	fmt.Println("PartTwo:", part2)
}

func partOne(input string) (int64, error) {
	buttons, err := parseButton(input)
	if err != nil {
		return 0, err
	}

	seen := reachable(buttons, 0, 3)
	var total int64

	for k := range seen {
		total += k
	}

	return total, nil
}

func partTwo(input string) (int64, error) {
	buttons, err := parseButton(input)
	if err != nil {
		return 0, err
	}

	seen := reachablePartTwo(buttons, 0, 9999)
	var total int64

	for k := range seen {
		total += k
	}

	return total, nil

}

func reachable(button []Button, start int64, maxPresses int) map[int64]bool {

	seen := make(map[int64]bool)
	frontier := []int64{start}

	for press := 0; press < maxPresses && len(frontier) > 0; press++ {
		var next []int64
		for _, val := range frontier {
			for _, btn := range button {
				res, ok := apply(val, btn)
				if !ok || seen[res] {
					continue
				}
				seen[res] = true
				next = append(next, res)
			}
		}
		frontier = next
	}

	return seen
}

func reachablePartTwo(button []Button, start int64, maxVal int64) map[int64]bool {

	seen := make(map[int64]bool)
	seen[start] = true
	frontier := []int64{start}

	for len(frontier) > 0 {
		var next []int64
		for _, val := range frontier {
			for _, btn := range button {
				res, ok := apply(val, btn)
				if !ok || seen[res] || res > maxVal {
					continue
				}
				seen[res] = true
				next = append(next, res)
			}
		}
		frontier = next
	}

	return seen
}

func parseButton(inp string) ([]Button, error) {

	input := strings.Fields(inp)
	buttons := make([]Button, len(input))

	for i, s := range input {

		token := strings.TrimSpace(s)
		token = strings.Trim(token, "[]")

		if token == "" {
			continue
		}

		if token == "oct" || token == "bksp" {
			buttons[i] = Button{Op: token, Arg: 0}
			continue
		}

		if from, to, ok := strings.Cut(token, "->"); ok {
			buttons[i] = Button{
				Op:   "replace",
				From: from,
				To:   to,
			}
			continue
		}

		if len(token) >= 2 && strings.ContainsAny(token, "+-*/") {
			args, err := strconv.ParseInt(token[1:], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d (%q): invalid arg: %w", i+1, token, err)
			}
			buttons[i] = Button{
				Op:  token[:1],
				Arg: args,
			}
			continue
		}

		arg, err := strconv.ParseInt(token, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d (%q): unknown button", i+1, token)
		}
		buttons[i] = Button{
			Arg: arg,
			Op:  "append",
		}

	}

	return buttons, nil
}

func apply(val int64, btn Button) (int64, bool) {

	switch btn.Op {
	case "+":
		return val + btn.Arg, true

	case "*":
		return val * btn.Arg, true

	case "/":
		if btn.Arg == 0 || val == 0 {
			return 0, false
		}
		return val / btn.Arg, true

	case "bksp":
		if val == 0 {
			return 0, false
		}
		return val / 10, true

	case "oct":
		s := strconv.FormatInt(val, 8)
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true

	case "replace":
		s := strconv.FormatInt(val, 10)
		replaced := strings.ReplaceAll(s, btn.From, btn.To)
		n, err := strconv.ParseInt(replaced, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true

	case "append":
		var s string
		if val == 0 {
			s = strconv.FormatInt(btn.Arg, 10)
		} else {
			s = strconv.FormatInt(val, 10) + strconv.FormatInt(btn.Arg, 10)
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	}

	return 0, false
}
