package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	lines, err := readLines("day6/input.txt")
	if err != nil {
		return err
	}

	if len(lines) == 0 {
		return nil
	}

	grid := padLines(lines)
	isEmptyCol := identifyEmptyCols(grid)

	grandTotal := 0
	inBlock := false
	startCol := -1

	for x := 0; x < len(grid[0]); x++ {
		if !isEmptyCol[x] {
			if !inBlock {
				inBlock = true
				startCol = x
			}
		} else {
			if inBlock {
				res, err := processBlock(grid, startCol, x-1)
				if err != nil {

					log.Printf("Block processing error at cols %d-%d: %v", startCol, x-1, err)
				} else {
					grandTotal += res
				}
				inBlock = false
			}
		}
	}

	if inBlock {
		res, err := processBlock(grid, startCol, len(grid[0])-1)
		if err != nil {
			log.Printf("Block processing error at cols %d-%d: %v", startCol, len(grid[0])-1, err)
		} else {
			grandTotal += res
		}
	}

	fmt.Println(grandTotal)
	return nil
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open input: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func padLines(lines []string) []string {
	maxLen := 0
	for _, l := range lines {
		if len(l) > maxLen {
			maxLen = len(l)
		}
	}
	padded := make([]string, len(lines))
	for i, l := range lines {
		padded[i] = l + strings.Repeat(" ", maxLen-len(l))
	}
	return padded
}

func identifyEmptyCols(grid []string) []bool {
	if len(grid) == 0 {
		return nil
	}
	width := len(grid[0])
	isEmpty := make([]bool, width)
	for x := 0; x < width; x++ {
		allSpaces := true
		for y := 0; y < len(grid); y++ {
			if grid[y][x] != ' ' {
				allSpaces = false
				break
			}
		}
		isEmpty[x] = allSpaces
	}
	return isEmpty
}

func processBlock(grid []string, startX, endX int) (int, error) {
	var nums []int
	var op rune

	for x := endX; x >= startX; x-- {
		var digits []rune
		for y := 0; y < len(grid); y++ {
			char := rune(grid[y][x])
			if unicode.IsDigit(char) {
				digits = append(digits, char)
			} else if char == '+' || char == '*' {
				op = char
			}
		}

		if len(digits) > 0 {
			valStr := string(digits)
			val, err := strconv.Atoi(valStr)
			if err != nil {

				return 0, fmt.Errorf("invalid number %s: %w", valStr, err)
			}
			nums = append(nums, val)
		}
	}

	if op == 0 {
		return 0, fmt.Errorf("missing operator")
	}
	if len(nums) == 0 {

		return 0, nil
	}

	res := 0
	if op == '+' {
		for _, n := range nums {
			res += n
		}
	} else if op == '*' {
		res = 1
		for _, n := range nums {
			res *= n
		}
	}

	return res, nil
}
