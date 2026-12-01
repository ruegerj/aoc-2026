package day01

import (
	"fmt"
	"os"
	"path"
	"strings"
	"testing"
)

var dailyInput string

func TestMain(m *testing.M) {
	input, err := os.ReadFile(path.Join("..", "data", "01.txt"))

	if err != nil {
		fmt.Println("Failed to load input file", err)
		os.Exit(1)
	}

	dailyInput = strings.TrimSpace(string(input))

	code := m.Run()
	os.Exit(code)
}

func TestPart1(t *testing.T) {
	expected := 66505852
	solution := Day01{}.Part1(dailyInput)

	if solution.Result.(int) != expected {
		t.Errorf("Expected %d, produced %d", expected, solution.Result)
	}
}

func TestPart2(t *testing.T) {
	expected := 192262290
	solution := Day01{}.Part2(dailyInput)

	if solution.Result.(int) != expected {
		t.Errorf("Expected %d, produced %d", expected, solution.Result)
	}
}
