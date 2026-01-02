package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {

	testFlag := flag.Bool("test", false, "Run internal test")
	flag.Parse()

	if *testFlag {
		runTest()
		return
	}

	grid, err := readInput("day7/input.txt")
	if err != nil {
		log.Fatalf("Failed to read input: %v", err)
	}

	startRow, startCol, found := findStart(grid)
	if !found {
		log.Fatalf("Start point 'S' not found in grid")
	}

	splits := simulate(grid, startRow, startCol)

	fmt.Println(splits)
}

func readInput(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func findStart(grid []string) (int, int, bool) {
	for r, row := range grid {
		for c, char := range row {
			if char == 'S' {
				return r, c, true
			}
		}
	}
	return -1, -1, false
}

func simulate(grid []string, sRow, sCol int) int64 {
	var totalSplits int64 = 0
	rows := len(grid)
	if rows == 0 {
		return totalSplits
	}
	cols := len(grid[0])

	currentBeams := make(map[int]bool)

	startR := sRow + 1
	if startR < rows {
		currentBeams[sCol] = true
	}

	for r := startR; r < rows; r++ {
		nextBeams := make(map[int]bool)

		for c := range currentBeams {

			if c < 0 || c >= cols {
				continue
			}

			cell := grid[r][c]

			switch cell {
			case '^':

				totalSplits++

				addBeam(nextBeams, c-1)

				addBeam(nextBeams, c+1)

			case '.', 'S':

				addBeam(nextBeams, c)
			default:

				addBeam(nextBeams, c)
			}
		}

		currentBeams = nextBeams
		if len(currentBeams) == 0 {
			break
		}
	}

	return totalSplits
}

func addBeam(beams map[int]bool, col int) {
	beams[col] = true
}

func runTest() {

	grid := []string{
		".S.",
		".^.",
		"...",
	}
	fmt.Printf("Test 1 Result: %v (Expected 1)\n", simulate(grid, 0, 1))

	grid2 := []string{
		".S.",
		".^.",
		"^.^",
	}
	fmt.Printf("Test 2 Result: %v (Expected 3)\n", simulate(grid2, 0, 1))
}
