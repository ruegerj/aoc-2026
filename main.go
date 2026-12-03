package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ruegerj/aoc-2026/day01"
	"github.com/ruegerj/aoc-2026/day02"
	"github.com/ruegerj/aoc-2026/day03"
	"github.com/ruegerj/aoc-2026/pkg/common"
	"github.com/ruegerj/aoc-2026/pkg/util"
)

func main() {
	fmt.Println(`      _    ___   ____   ____   ___ ____   __		`)
	fmt.Println(`     / \  / _ \ / ___| |___ \ / _ \___ \ / /_		`)
	fmt.Println(`    / _ \| | | | |       __) | | | |__) | '_ \		`)
	fmt.Println(`   / ___ \ |_| | |___   / __/| |_| / __/| (_) |	`)
	fmt.Println(`  /_/   \_\___/ \____| |_____|\___/_____|\___/ 	`)
	fmt.Println("🎄 Happy Coding & festive season")

	dayArg := os.Args[1]
	printHelp := strings.Contains(dayArg, "help") || strings.Contains(dayArg, "h")

	if printHelp {
		fmt.Println("usage: go run . <day-nr>")
		return
	}

	dayNr, err := strconv.Atoi(dayArg)

	if err != nil {
		fmt.Println("❌ Invalid day number...")
		return
	}

	dayRegistry := map[int]common.Day{
		1: day01.Day01{},
		2: day02.Day02{},
		3: day03.Day03{},
	}
	requestedDay, found := dayRegistry[dayNr]

	if !found {
		fmt.Println("🛠  Not implemented")
		return
	}

	runDay(dayNr, requestedDay)
}

func runDay(nr int, day common.Day) {
	input := common.LoadDailyInput(nr)
	normalizedNr := util.PadNumber(nr)

	fmt.Printf("\n⭐️ Day %s\n", normalizedNr)

	start1 := time.Now()
	solution1 := day.Part1(input)
	solution1.Print(time.Since(start1))

	start2 := time.Now()
	solution2 := day.Part2(input)
	solution2.Print(time.Since(start2))
}
