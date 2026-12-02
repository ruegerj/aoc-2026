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
		distance := calcDistance(current, next)
		totalDistance += distance
		current = next
	}

	return common.NewSolution(1, totalDistance)
}

func (d Day02) Part2(input string) *common.Solution {
	instructions := []rune(util.Lines(input)[0])
	instructionCounts := countInstructions(instructions)

	optimizedDistance := 0
	current := 'r'
	for len(instructionCounts) > 0 {
		nextBest := nextBestInstruction(instructionCounts, current)
		optimizedDistance += calcDistance(current, nextBest)

		newCount := instructionCounts[nextBest] - 1
		instructionCounts[nextBest] = newCount
		if newCount == 0 {
			delete(instructionCounts, nextBest)
		}
		current = nextBest
	}

	return common.NewSolution(2, optimizedDistance)
}

func countInstructions(instructions []rune) map[rune]int {
	counts := make(map[rune]int)
	for _, instruction := range instructions {
		count := counts[instruction]
		count += 1
		counts[instruction] = count
	}
	return counts
}

func nextBestInstruction(instructionCounts map[rune]int, current rune) rune {
	var nextBest rune
	var nextBestDistance int

	for instr, count := range instructionCounts {
		if count == 0 {
			continue
		}

		distance := calcDistance(current, instr)
		if distance > nextBestDistance {
			nextBest = instr
			nextBestDistance = distance
			continue
		}
	}

	return nextBest
}

func calcDistance(from, to rune) int {
	distance := stepCount[to] - stepCount[from]
	if distance <= 0 {
		distance = 6 + distance
	}
	return distance
}
