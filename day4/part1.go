package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var grid []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) > 0 {
			grid = append(grid, line)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	rows := len(grid)
	if rows == 0 {
		fmt.Println(0)
		return
	}

	accessibleCount := 0

	dirs := [][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	for r := 0; r < rows; r++ {

		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == '@' {
				neighborCount := 0
				for _, d := range dirs {
					nr, nc := r+d[0], c+d[1]
					if nr >= 0 && nr < rows && nc >= 0 && nc < len(grid[nr]) {
						if grid[nr][nc] == '@' {
							neighborCount++
						}
					}
				}

				if neighborCount < 4 {
					accessibleCount++
				}
			}
		}
	}

	fmt.Println(accessibleCount)
}
