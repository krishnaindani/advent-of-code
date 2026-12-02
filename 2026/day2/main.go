package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
)

var (
	sequence = "roygbv"
)

func main() {

	input, err := utils.ReadString(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("partOne", partOne(input))
}

func partOne(word string) int {

	pos := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	count := 0
	last := byte('r')

	for i := 0; i < len(word); i++ {
		diff := pos[word[i]] - pos[last]
		if diff <= 0 {
			diff += 6
		}
		count += diff
		last = word[i]
	}

	return count
}
