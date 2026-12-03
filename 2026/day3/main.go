package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"sort"
	"time"
)

type position struct {
	x int
	y int
}

func main() {
	t := time.Now()
	input, err := utils.ReadMatrix(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part One:", partOne(input))
	fmt.Println("Part Two:", partTwo(input))
	utils.TimeTrack(t)
}

func isValid(m, n, x, y int) bool {
	return x >= 0 && x < m && y >= 0 && y < n
}

func partOne(input [][]string) int {
	m, n := len(input), len(input[0])
	count := 0

	for i := range m {
		for j := range n {
			if input[i][j] == "#" {
				for k := j + 1; k < n; k++ {
					if input[i][k] == "#" {
						width := k - j
						if isValid(m, n, i+width, j) && input[i+width][j] == "#" &&
							isValid(m, n, i+width, k) && input[i+width][k] == "#" {
							count++
						}
					}
				}
			}
		}
	}

	return count
}

func partTwo(input [][]string) int {

	trees := make([]position, 0)
	treeSet := make(map[position]struct{})

	for i := range input {
		for j := range input[i] {
			if input[i][j] == "#" {
				trees = append(trees, position{i, j})
				treeSet[position{i, j}] = struct{}{}
			}
		}
	}

	seen := make(map[[4]position]struct{})

	for i := range len(trees) {
		for j := i + 1; j < len(trees); j++ {
			p1 := trees[i]
			p2 := trees[j]
			dr := p2.x - p1.x
			dc := p2.y - p1.y

			// Check both 90-degree perpendicular directions from edge p1 -> p2.
			perps := [][]int{
				{-dc, dr},
				{dc, -dr},
			}

			for _, perp := range perps {
				p3 := position{p1.x + perp[0], p1.y + perp[1]}
				p4 := position{p2.x + perp[0], p2.y + perp[1]}

				if _, ok := treeSet[p3]; !ok {
					continue
				}

				if _, ok := treeSet[p4]; !ok {
					continue
				}

				corners := [4]position{p1, p2, p3, p4}
				sort.Slice(corners[:], func(i, j int) bool {
					if corners[i].x == corners[j].x {
						return corners[i].y < corners[j].y
					}
					return corners[i].x < corners[j].x
				})
				seen[corners] = struct{}{}
			}

		}

	}

	return len(seen)
}
