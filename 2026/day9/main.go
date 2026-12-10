package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
)

// EdgeState tracks what a '.' cell knows about one of its 4 borders.
type EdgeState int

const (
	UnKnown EdgeState = iota
	Yes
	No
)

// Connections represents the 4 directions of a pipe shape.
// Because all fields are bools, Go lets you use this struct directly as a map key!
type Connections struct {
	up, right, down, left bool
}

// Forward lookup: known pipe character -> its active directions.
var charToConn = map[byte]Connections{
	'|': {up: true, down: true},
	'-': {left: true, right: true},
	'F': {down: true, right: true},
	'7': {down: true, left: true},
	'L': {up: true, right: true},
	'J': {up: true, left: true},
}

// Reverse lookup: resolved Connections struct -> pipe character to write back into grid[r][c].
var connToChar = map[Connections]byte{
	{up: true, down: true}:    '|',
	{left: true, right: true}: '-',
	{down: true, right: true}: 'F',
	{down: true, left: true}:  '7',
	{up: true, right: true}:   'L',
	{up: true, left: true}:    'J',
}

// Base print time (in microseconds) for scoring at the end.
var baseCost = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

// checkNeighbor inspects neighbor (nr, nc) and returns Yes, No, or Unknown.
// Pass a tiny selector (or direction enum) telling it which field of the neighbor's
// Connections struct points BACK into our current cell (e.g., for Up neighbor, check neighbor.down).
func checkNeighbor(grid [][]byte, nr, nc int, dir string) EdgeState {

	rows, cols := len(grid), len(grid[0])

	// 1. Out of bounds or '#' -> return No
	if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
		return No
	}

	neighbor := grid[nr][nc]

	if neighbor == '#' {
		return No
	}
	// 2. '.' -> return Unknown

	if neighbor == '.' {
		return UnKnown
	}
	// 3. Look up grid[nr][nc] in charToConn -> return Yes if pointsBack(conn) is true, else No
	conn, ok := charToConn[neighbor]
	if !ok {
		return UnKnown
	}

	switch dir {
	case "up":
		if conn.down {
			return Yes
		}
		return No
	case "right":
		if conn.left {
			return Yes
		}
		return No
	case "down":
		if conn.up {
			return Yes
		}
		return No
	case "left":
		if conn.right {
			return Yes
		}
		return No
	default:
		return UnKnown
	}
}

// tryResolveCell checks the 4 neighbors of '.' at (r, c).
// If yesCount == 2 or noCount == 2, it returns (resolvedByte, true); otherwise ('.', false).
func tryResolveCell(grid [][]byte, r, c int) (byte, bool) {

	// 1. Check all 4 neighbors relative to (r, c)
	upState := checkNeighbor(grid, r-1, c, "up")
	rightState := checkNeighbor(grid, r, c+1, "right")
	downState := checkNeighbor(grid, r+1, c, "down")
	leftState := checkNeighbor(grid, r, c-1, "left")

	// 2. Tally how many directions are confirmed Yes vs. confirmed No
	states := []EdgeState{upState, rightState, downState, leftState}
	yesCount, noCount := 0, 0

	for _, state := range states {
		if state == Yes {
			yesCount++
		} else if state == No {
			noCount++
		}
	}

	// 3. Build the Connections struct only if we know the exact 2 active sides
	var conn Connections
	switch {
	case yesCount == 2:
		conn = Connections{
			up:    upState == Yes,
			right: rightState == Yes,
			down:  downState == Yes,
			left:  leftState == Yes,
		}
	case noCount == 2:
		conn = Connections{
			up:    upState != No,
			right: rightState != No,
			down:  downState != No,
			left:  leftState != No,
		}
	default:
		return '.', false
	}

	ch, ok := connToChar[conn]
	if !ok {
		return '.', false
	}
	return ch, true

}

func repairBoard(grid [][]byte) {

	for {

		changed := false

		for r := range grid {
			for c := 0; c < len(grid[0]); c++ {

				if grid[r][c] != '.' {
					continue
				}

				if newCh, ok := tryResolveCell(grid, r, c); ok {
					grid[r][c] = newCh
					changed = true
				}
			}
		}

		if !changed {
			break
		}

	}

}

func calculatePrintTime(grid [][]byte) int {

	totalTime := 0

	for r := range grid {
		for c := 0; c < len(grid[0]); c++ {
			cost, isPipe := baseCost[grid[r][c]]
			if !isPipe {
				continue
			}

			posFactor := 1 + r + c*1000
			totalTime += cost * posFactor
		}
	}

	return totalTime
}

func partOne(grid [][]byte) int {
	repairBoard(grid)
	return calculatePrintTime(grid)
}

func main() {

	input, err := utils.ReadMatrixByte(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("partOne:", partOne(input))

}
