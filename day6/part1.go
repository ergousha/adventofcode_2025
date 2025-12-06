package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.Open("day6/input.txt")
	if err != nil {
		return fmt.Errorf("failed to open input: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanning error: %w", err)
	}

	if len(lines) == 0 {
		return nil
	}

	maxLen := 0
	for _, l := range lines {
		if len(l) > maxLen {
			maxLen = len(l)
		}
	}
	for i := range lines {
		if len(lines[i]) < maxLen {
			lines[i] = lines[i] + strings.Repeat(" ", maxLen-len(lines[i]))
		}
	}

	isEmptyCol := make([]bool, maxLen)
	for x := 0; x < maxLen; x++ {
		allSpaces := true
		for y := 0; y < len(lines); y++ {
			if lines[y][x] != ' ' {
				allSpaces = false
				break
			}
		}
		isEmptyCol[x] = allSpaces
	}

	grandTotal := 0

	inBlock := false
	startCol := -1

	processBlock := func(start, end int) {
		var nums []int
		var op string

		for y := 0; y < len(lines); y++ {

			chunk := lines[y][start : end+1]
			trimmed := strings.TrimSpace(chunk)
			if trimmed == "" {
				continue
			}

			if strings.ContainsAny(trimmed, "+*") {
				if strings.Contains(trimmed, "+") {
					op = "+"
				} else if strings.Contains(trimmed, "*") {
					op = "*"
				}
			} else {

				val, err := strconv.Atoi(trimmed)
				if err != nil {

					continue
				}
				nums = append(nums, val)
			}
		}

		if op == "" {

			return
		}
		if len(nums) == 0 {
			return
		}

		blockRes := 0
		if op == "+" {
			for _, n := range nums {
				blockRes += n
			}
		} else if op == "*" {
			blockRes = 1
			for _, n := range nums {
				blockRes *= n
			}
		}
		grandTotal += blockRes
	}

	for x := 0; x < maxLen; x++ {
		if !isEmptyCol[x] {
			if !inBlock {
				inBlock = true
				startCol = x
			}
		} else {
			if inBlock {
				processBlock(startCol, x-1)
				inBlock = false
			}
		}
	}

	if inBlock {
		processBlock(startCol, maxLen-1)
	}

	fmt.Println(grandTotal)
	return nil
}
