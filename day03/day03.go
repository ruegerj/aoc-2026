package day03

import (
	"github.com/ruegerj/aoc-2026/pkg/common"
	"github.com/ruegerj/aoc-2026/pkg/util"
)

const TREE = '#'

type Day03 struct{}

func (d Day03) Part1(input string) *common.Solution {
	forest := parseForest(input)
	gridSize := len(forest)
	squareCount := 0

	for i, row := range forest {
		for j, col := range row {
			if col != TREE {
				continue
			}

			for k := 1; k < gridSize; k++ {
				exceedsGrid := i+k >= gridSize || j+k >= gridSize
				if exceedsGrid {
					break
				}

				tl := forest[i][j]
				tr := forest[i][j+k]
				bl := forest[i+k][j]
				br := forest[i+k][j+k]

				if isSquare(tl, tr, bl, br) {
					squareCount++
				}
			}
		}
	}

	return common.NewSolution(1, squareCount)
}

func (d Day03) Part2(input string) *common.Solution {
	forest := parseForest(input)
	squareCount := 0
	gridLen := len(forest)

	for i, row := range forest {
		for j, _ := range row {
			for k := 1; i+k < gridLen && j+k < gridLen; k++ {
				for deg := 0; deg < k; deg++ {
					tl := forest[i][j+deg]
					tr := forest[i+deg][j+k]
					bl := forest[i+k-deg][j]
					br := forest[i+k][j+k-deg]
					if isSquare(tl, tr, bl, br) {
						squareCount++
					}
				}
			}
		}
	}

	return common.NewSolution(2, squareCount)
}

func parseForest(raw string) [][]rune {
	rows := util.Lines(raw)
	forest := make([][]rune, len(rows))
	for i := range rows {
		cols := []rune(rows[i])
		forest[i] = cols
	}
	return forest
}

func isSquare(tr, tl, bl, br rune) bool {
	return tl == TREE && tr == TREE && bl == TREE && br == TREE
}
