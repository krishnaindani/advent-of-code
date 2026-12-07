package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"slices"
	"strconv"
	"strings"
)

const (
	RuleAt RuleKind = iota
	RuleFrom
	RuleBetween
)

type (
	Point struct {
		X int
		Y int
	}

	RuleKind int

	Rule struct {
		Kind    RuleKind
		Pos     Point
		Offset  Point
		TargetA string
		TargetB string
	}

	RuleMatch struct {
		Owner string
		Rule  Rule
	}
)

func main() {
	input, err := utils.ReadLines(utils.InputFile())
	if err != nil {
		log.Fatal("read input:", err)
	}
	//fmt.Println("input:", input)

	parsed := parseInput(input)
	//fmt.Println("parsed:", parsed)

	pt, err := partOne(parsed)
	if err != nil {
		log.Fatal("part one:", err)
	}
	fmt.Println("part one:", pt)

	pt, err = partTwo(parsed)
	if err != nil {
		log.Fatal("part two:", err)
	}
	fmt.Println("part two:", pt)
}

func partOne(input map[string][]Rule) (Point, error) {

	return resolve("SHOVEL", input, make(map[string]Point), make(map[string]bool))
}

func partTwo(input map[string][]Rule) (Point, error) {

	allRulesX := findRulesWithX(input)
	if len(allRulesX) == 0 {
		return Point{}, fmt.Errorf("no rules found")
	}

	ownerPt, otherPt, err := getKnownPoints(allRulesX[0], input, make(map[string]Point), make(map[string]bool))
	if err != nil {
		return Point{}, err
	}

	return computeX(allRulesX[0], ownerPt, otherPt), nil
}

func computeX(m RuleMatch, owner, other Point) Point {

	switch m.Rule.Kind {
	case RuleBetween:
		return Point{
			X: owner.X*2 - other.X,
			Y: owner.Y*2 - other.Y,
		}
	case RuleFrom:
		return Point{
			X: owner.X - m.Rule.Offset.X,
			Y: owner.Y - m.Rule.Offset.Y,
		}
	}

	return Point{}
}

func getKnownPoints(
	m RuleMatch,
	rules map[string][]Rule,
	memo map[string]Point,
	visiting map[string]bool) (Point, Point, error) {

	var ownerPt, otherPt Point

	ownerPt, err := resolve(m.Owner, rules, memo, visiting)
	if err != nil {
		return Point{}, Point{}, err
	}

	if m.Rule.Kind == RuleBetween {
		oth := m.Rule.TargetA
		if oth == "X" {
			oth = m.Rule.TargetB
		}
		otherPt, err = resolve(oth, rules, memo, visiting)
		if err != nil {
			return Point{}, Point{}, err
		}
	}

	return ownerPt, otherPt, nil
}

func findRulesWithX(rules map[string][]Rule) []RuleMatch {

	var out []RuleMatch
	for owner, ruleList := range rules {
		for _, r := range ruleList {
			if owner == "X" || r.TargetA == "X" || r.TargetB == "X" {
				out = append(out, RuleMatch{
					Owner: owner,
					Rule:  r,
				})
			}
		}
	}

	return out
}

func resolve(name string,
	rules map[string][]Rule,
	memo map[string]Point,
	visiting map[string]bool) (Point, error) {

	if v, ok := memo[name]; ok {
		return v, nil
	}

	//cycle detection
	if visiting[name] {
		return Point{}, fmt.Errorf("cycle detected at %s", name)
	}

	ruleList, ok := rules[name]
	if !ok || len(ruleList) == 0 {
		return Point{}, fmt.Errorf("rule not found for %s", name)
	}

	rule := ruleList[0]

	visiting[name] = true
	defer delete(visiting, name)

	var pt Point

	switch rule.Kind {
	case RuleAt:
		pt = rule.Pos

	case RuleFrom:
		base, err := resolve(rule.TargetA, rules, memo, visiting)
		if err != nil {
			return Point{}, err
		}

		pt = Point{
			X: base.X + rule.Offset.X,
			Y: base.Y + rule.Offset.Y,
		}

	case RuleBetween:
		a, err := resolve(rule.TargetA, rules, memo, visiting)
		if err != nil {
			return Point{}, err
		}

		b, err := resolve(rule.TargetB, rules, memo, visiting)
		if err != nil {
			return Point{}, err
		}

		pt = Point{
			X: (a.X + b.X) / 2,
			Y: (a.Y + b.Y) / 2,
		}

	}

	memo[name] = pt
	return pt, nil
}

func parseInput(input []string) map[string][]Rule {

	out := make(map[string][]Rule)

	for _, line := range input {
		line = strings.TrimSpace(line)
		words := strings.Fields(line)

		switch {
		case slices.Contains(words, "at"):
			node := words[0]
			pos := strings.Split(words[len(words)-1], ",")
			a, b := pos[0], pos[1]
			aInt, _ := strconv.Atoi(a)
			bInt, _ := strconv.Atoi(b)

			out[node] = append(out[node], Rule{
				Kind: RuleAt,
				Pos:  Point{X: aInt, Y: bInt},
			})

		case slices.Contains(words, "between"):

			node := words[0]
			targetA := words[len(words)-3]
			targetB := words[len(words)-1]

			out[node] = append(out[node], Rule{
				Kind:    RuleBetween,
				TargetA: targetA,

				TargetB: targetB,
			})

		case slices.Contains(words, "from"):
			node := words[0]
			pos := strings.Split(words[2], ",")
			a, b := pos[0], pos[1]
			aInt, _ := strconv.Atoi(a)
			bInt, _ := strconv.Atoi(b)
			nodeTwo := words[len(words)-1]

			out[node] = append(out[node], Rule{
				Kind:    RuleFrom,
				Pos:     Point{},
				Offset:  Point{X: aInt, Y: bInt},
				TargetA: nodeTwo,
				TargetB: "",
			})

		}
	}

	return out
}
