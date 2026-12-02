package day02

import (
	"github.com/ruegerj/aoc-2026/pkg/common"
	"github.com/ruegerj/aoc-2026/pkg/util"
)

type Day02 struct{}

var stepCount map[rune]int = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func (d Day02) Part1(input string) *common.Solution {
	instructions := []rune(util.Lines(input)[0])
	totalDistance := 0
	current := 'r'

	for _, next := range instructions {
		distance := stepCount[next] - stepCount[current]
		if distance <= 0 {
			distance = 6 + distance
		}
		totalDistance += distance
		current = next
	}

	return common.NewSolution(1, totalDistance)
}

func (d Day02) Part2(input string) *common.Solution {
	return common.NewSolution(2, -1)
}
