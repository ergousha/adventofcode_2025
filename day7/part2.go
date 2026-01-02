package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

type coord struct {
	r, c int
}

func main() {

	testFlag := flag.Bool("test", false, "Run internal test")
	flag.Parse()

	if *testFlag {
		runTest()
		return
	}

	inputPath := "day7/input.txt"
	grid, err := readInput(inputPath)
	if err != nil {
		log.Fatalf("Failed to read input from %s: %v", inputPath, err)
	}

	sR, sC, found := findStart(grid)
	if !found {
		log.Fatalf("Start 'S' not found in grid")
	}

	memo := make(map[coord]int64)
	total := countTimelines(grid, sR+1, sC, memo)

	fmt.Println(total)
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

func countTimelines(grid []string, r, c int, memo map[coord]int64) int64 {
	rows := len(grid)
	if rows == 0 {
		return 0
	}
	cols := len(grid[0])

	if c < 0 || c >= cols {
		return 0
	}

	if r >= rows {
		return 1
	}

	key := coord{r, c}
	if v, ok := memo[key]; ok {
		return v
	}

	cell := grid[r][c]
	var res int64

	switch cell {
	case '^':

		left := countTimelines(grid, r+1, c-1, memo)
		right := countTimelines(grid, r+1, c+1, memo)
		res = left + right

	case '.', 'S':

		res = countTimelines(grid, r+1, c, memo)

	default:

		res = countTimelines(grid, r+1, c, memo)
	}

	memo[key] = res
	return res
}

func runTest() {

	grid1 := []string{
		".S.",
		".^.",
		"...",
	}
	memo1 := make(map[coord]int64)
	fmt.Printf("Test 1: %d (Expected 2)\n", countTimelines(grid1, 1, 1, memo1))

	grid2 := []string{
		".S.",
		".^.",
		"^.^",
	}
	memo2 := make(map[coord]int64)
	fmt.Printf("Test 2: %d (Expected 2)\n", countTimelines(grid2, 1, 1, memo2))
}
