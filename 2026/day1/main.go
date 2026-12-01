package main

import (
	"container/heap"
	"fmt"
	"log"

	"github/krishnaindani/advent-of-code/utils"
)

func main() {
	input, err := utils.ReadInts(utils.InputFile())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("partOne", partOne(input))
	fmt.Println("partTwo", partTwo(input))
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
