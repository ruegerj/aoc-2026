package day01

import (
	"container/heap"

	"github.com/ruegerj/aoc-2026/pkg/common"
	"github.com/ruegerj/aoc-2026/pkg/util"
)

type Day01 struct{}

func (d Day01) Part1(input string) *common.Solution {
	lines := util.Lines(input)
	counts := make(map[int]int)

	for _, line := range lines {
		num := util.MustParseInt(line)
		count := 0
		if prevCount, exists := counts[num]; exists {
			count = prevCount
		}
		count++
		counts[num] = count
	}

	numHeap := &numberCountHeap{mostCommon: true}
	for num, count := range counts {
		heap.Push(numHeap, numberCount{
			number: num,
			count:  count,
		})
	}

	a := heap.Pop(numHeap).(numberCount)
	b := heap.Pop(numHeap).(numberCount)
	c := heap.Pop(numHeap).(numberCount)
	mostCommonSum := a.number * b.number * c.number

	return common.NewSolution(1, mostCommonSum)
}

func (d Day01) Part2(input string) *common.Solution {
	lines := util.Lines(input)
	counts := make(map[int]int)

	for _, line := range lines {
		num := util.MustParseInt(line)
		count := 0
		if prevCount, exists := counts[num]; exists {
			count = prevCount
		}
		count++
		counts[num] = count
	}

	numHeap := &numberCountHeap{mostCommon: false}
	for num, count := range counts {
		heap.Push(numHeap, numberCount{
			number: num,
			count:  count,
		})
	}

	a := heap.Pop(numHeap).(numberCount)
	b := heap.Pop(numHeap).(numberCount)
	c := heap.Pop(numHeap).(numberCount)
	leastCommonSum := a.number * b.number * c.number

	return common.NewSolution(2, leastCommonSum)
}

type numberCount struct {
	number int
	count  int
}
type numberCountHeap struct {
	items      []numberCount
	mostCommon bool
}

func (nc numberCountHeap) Len() int {
	return len(nc.items)
}

func (nc numberCountHeap) Less(i, j int) bool {
	if nc.mostCommon {
		return nc.items[i].count > nc.items[j].count
	}
	return nc.items[i].count < nc.items[j].count
}

func (nc numberCountHeap) Swap(i, j int) {
	nc.items[i], nc.items[j] = nc.items[j], nc.items[i]
}

func (nc *numberCountHeap) Push(x any) {
	nc.items = append(nc.items, x.(numberCount))
}

func (nc *numberCountHeap) Pop() any {
	old := nc.items
	n := len(old)
	popped := old[n-1]
	nc.items = old[:n-1]
	return popped
}
