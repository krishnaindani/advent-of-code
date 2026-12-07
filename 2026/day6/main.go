package main

import (
	"fmt"
	"github/krishnaindani/advent-of-code/utils"
	"log"
	"slices"
	"strings"
)

type point struct {
	x, y int
}

func main() {
	input, err := utils.ReadLines(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}
	//fmt.Println("input", input)

	parsed, err := parseInput(input)
	if err != nil {
		log.Fatal(err)
	}

	//fmt.Println("parsed", parsed)

	graph, err := buildGrid(parsed)
	if err != nil {
		log.Fatal(err)
	}

	//fmt.Println("graph", graph)

	fmt.Println("partOne", partOne(graph))
	fmt.Println("partTwo", partTwo(graph))
}

func partOne(grid [][]string) string {
	m, n := len(grid), len(grid[0])
	return grid[m/2][n/2]
}

func partTwo(grid [][]string) point {

	pos := make(map[string]point)

	for i := range grid {
		for j := range grid[i] {
			if len(pos) == 4 {
				break
			}

			switch grid[i][j] {
			case "1":
				pos["1"] = point{i, j}
			case "2":
				pos["2"] = point{i, j}
			case "3":
				pos["3"] = point{i, j}
			case "2026":
				pos["2026"] = point{i, j}
			}
		}
	}

	p1 := transform(pos["1"])
	p2 := transform(pos["2"])
	p3 := transform(pos["3"])
	pTarget := transform(pos["2026"])

	// Target coordinates from the puzzle
	t1 := point{47, 30}
	t2 := point{29, 59}
	t3 := point{56, 35}

	for i := range 8 {
		// 1. Find the shift that moves light "1" to t1
		dx := t1.x - p1[i].x
		dy := t1.y - p1[i].y

		// 2. Check if that same shift puts "2" on t2 and "3" on t3
		match2 := p2[i].x+dx == t2.x && p2[i].y+dy == t2.y
		match3 := p3[i].x+dx == t3.x && p3[i].y+dy == t3.y

		if match2 && match3 {
			return point{
				pTarget[i].x + dx,
				pTarget[i].y + dy,
			}
		}

	}

	return point{}
}

func transform(p point) []point {
	return []point{
		{p.x, p.y},
		{-p.x, p.y},
		{p.x, -p.y},
		{-p.x, -p.y},
		{p.y, p.x},
		{-p.y, p.x},
		{p.y, -p.x},
		{-p.y, -p.x},
	}
}

func buildGrid(graph map[string][]string) ([][]string, error) {

	visited := make(map[string]bool, len(graph))

	//1. fine the corners
	var corner string

	for origin, neighbors := range graph {
		if len(neighbors) == 2 {
			corner = origin
			break
		}
	}

	row0 := []string{corner}
	visited[corner] = true

	//build first row
	curr := graph[corner][0]
	for {
		row0 = append(row0, curr)
		visited[curr] = true

		if len(graph[curr]) == 2 {
			break
		}

		for _, neighbor := range graph[curr] {
			if !visited[neighbor] && len(graph[neighbor]) <= 3 {
				curr = neighbor
				break
			}
		}
	}

	grid := [][]string{row0}

	for {

		prevRow := grid[len(grid)-1]
		nextFirst := ""

		for _, neighbor := range graph[prevRow[0]] {
			if !visited[neighbor] {
				nextFirst = neighbor
				break
			}
		}

		if nextFirst == "" {
			break
		}

		row := make([]string, len(prevRow))
		row[0] = nextFirst
		visited[nextFirst] = true

		for c := 1; c < len(prevRow); c++ {
			node := commonUnvisited(graph[prevRow[c]], graph[row[c-1]], visited)
			if node == "" {
				return nil, fmt.Errorf("no corner found for %s", graph[prevRow[c]])
			}
			row[c] = node
			visited[node] = true

		}

		grid = append(grid, row)
	}

	return grid, nil
}

func commonUnvisited(a, b []string, visited map[string]bool) string {

	for _, x := range a {
		if visited[x] {
			continue
		}

		for _, y := range b {
			if x == y {
				return y
			}
		}
	}

	return ""
}

func parseInput(input []string) (map[string][]string, error) {

	graph := make(map[string][]string)

	for _, line := range input {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "-")
		origin := strings.TrimSpace(parts[0])
		for _, neighbor := range strings.Split(strings.TrimSpace(parts[1]), ",") {
			neighbor = strings.TrimSpace(neighbor)
			if neighbor == "" {
				continue
			}

			if !slices.Contains(graph[origin], neighbor) {
				graph[origin] = append(graph[origin], neighbor)
			}

			if !slices.Contains(graph[neighbor], origin) {
				graph[neighbor] = append(graph[neighbor], origin)
			}
		}
	}

	return graph, nil
}
