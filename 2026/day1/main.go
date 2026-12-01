package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	input, err := readInput()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("partOne", partOne(input))
	fmt.Println("partOne", partTwo(input))
}

func partOne(input []int) int {

	freq := make(map[int]int)

	for _, n := range input {
		freq[n]++
	}

	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	for k, v := range freq {
		heap.Push(&pq, &Item{
			num:  k,
			freq: v,
			part: 1,
		})

		if pq.Len() > 3 {
			heap.Pop(&pq)
		}
	}

	ans := 1

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		ans *= item.num
	}

	return ans
}

func partTwo(input []int) int {

	freq := make(map[int]int)

	for _, n := range input {
		freq[n]++
	}

	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	for k, v := range freq {
		heap.Push(&pq, &Item{
			num:  k,
			freq: v,
			part: 2,
		})

		if pq.Len() > 3 {
			heap.Pop(&pq)
		}
	}

	ans := 1

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		ans *= item.num
	}

	return ans
}

func readInput() ([]int, error) {

	file, err := os.Open("data.txt")
	if err != nil {
		log.Printf("Couldn't open file: %v", err)
		return nil, err
	}

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Printf("unable to close file: %v", err)
		}
	}(file)

	scanner := bufio.NewScanner(file)
	input := make([]int, 0)

	for scanner.Scan() {
		line := scanner.Text()
		i, err := strconv.Atoi(line)
		if err != nil {
			log.Printf("Couldn't parse %s: %v", line, err)
			return nil, err
		}
		input = append(input, i)
	}

	return input, nil
}

type Item struct {
	num  int
	freq int
	part int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].part == 2 {
		return pq[i].freq > pq[j].freq
	}
	return pq[i].freq < pq[j].freq
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(*Item))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	x := old[n-1]
	*pq = old[0 : n-1]
	return x
}
