package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"strings"
)

func main() {

	input, err := utils.ReadLines(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("part1", partOne(input))
	fmt.Println("part2", partTwo(strings.Join(input, "")))
}

func partOne(input []string) int {

	count := 0

	for _, inp := range input {

		for i := 1; i <= len(inp); i++ {
			if canUsePatternLength(inp, i) {
				count += i
				break
			}
		}

	}

	return count
}

func partTwo(input string) int {

	count := 0

	for i := 1; i <= len(input); i++ {
		if canUsePatternLength(input, i) {
			count += i
			break
		}

	}

	return count
}

func canUsePatternLength(barcode string, k int) bool {

	groupColor := make([]byte, k)

	for i := 0; i < len(barcode); i++ {
		ch := barcode[i]
		slot := i % k

		if ch == '?' {
			continue
		}

		if groupColor[slot] == 0 {
			groupColor[slot] = ch
		} else if groupColor[slot] != ch {
			return false
		}
	}

	return true
}
