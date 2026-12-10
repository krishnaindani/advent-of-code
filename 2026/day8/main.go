package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"slices"
	"strconv"
	"strings"
)

type Input struct {
	Seed   string
	Start  int
	Length int
}

func main() {
	input, err := utils.ReadLines(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}

	parsed := parseInput(input)
	fmt.Println("Parsed Input:", parsed)
	fmt.Println("Part One:", partOne(parsed))
	fmt.Println("Part Two:", partTwo(parsed))
}

func partOne(input Input) string {

	buf := []byte(input.Seed)
	targetLen := input.Length + input.Start - 1

	for step := 1; step < targetLen; step++ {
		chunk := slices.Clone(buf[step-1 : step+step-1])
		slices.Reverse(chunk)
		buf = append(buf, chunk...)
	}

	return string(buf[input.Start-1 : targetLen])
}

func partTwo(input Input) string {

	input.Start += 100000000000000
	password := make([]byte, input.Length)

	for i := 0; i < input.Length; i++ {
		password[i] = getCharAt(input.Seed, input.Start+i)
	}

	return string(password)
}

func getCharAt(seed string, pos int) byte {

	seedLen := len(seed)

	for pos > seedLen {

		step := 1
		prevLen := seedLen

		for step+prevLen < pos {
			prevLen += step
			step++
		}

		offset := pos - prevLen
		lastCopiedSlot := 2*step - 1
		pos = lastCopiedSlot - (offset - 1)
	}

	return seed[pos-1]
}

func parseInput(input []string) Input {

	var inp Input

	for _, line := range input {
		line = strings.TrimSpace(line)
		words := strings.Split(line, ":")

		if words[0] == "Seed" {
			inp.Seed = strings.TrimSpace(words[1])
		}

		if words[0] == "Password start" {
			inp.Start, _ = strconv.Atoi(strings.TrimSpace(words[1]))
		}

		if words[0] == "Password length" {
			inp.Length, _ = strconv.Atoi(strings.TrimSpace(words[1]))
		}
	}

	return inp
}
