package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	inputPath := "day10/input.txt"
	file, err := os.Open(inputPath)
	if err != nil {

		log.Fatalf("Failed to open input file %s: %v", inputPath, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	totalButtonPresses := 0

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		minPresses, err := solveMachine(line)
		if err != nil {
			log.Fatalf("Line %d: %v", lineNum, err)
		}
		totalButtonPresses += minPresses
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Scanning error: %v", err)
	}

	fmt.Println(totalButtonPresses)
}

func solveMachine(line string) (int, error) {

	lb := strings.Index(line, "[")
	rb := strings.Index(line, "]")
	if lb == -1 || rb == -1 || rb < lb {
		return 0, fmt.Errorf("malformed light pattern")
	}
	patternStr := line[lb+1 : rb]

	rest := line[rb+1:]

	braceIdx := strings.Index(rest, "{")
	if braceIdx != -1 {
		rest = rest[:braceIdx]
	}

	var buttons [][]int

	for {
		lp := strings.Index(rest, "(")
		if lp == -1 {
			break
		}
		rp := strings.Index(rest, ")")
		if rp == -1 {
			return 0, fmt.Errorf("mismatched parentheses for buttons")
		}

		content := rest[lp+1 : rp]
		parts := strings.Split(content, ",")
		var btn []int
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			val, err := strconv.Atoi(p)
			if err != nil {
				return 0, fmt.Errorf("invalid button index: %s", p)
			}
			btn = append(btn, val)
		}
		buttons = append(buttons, btn)
		rest = rest[rp+1:]
	}

	maxLight := len(patternStr) - 1
	for _, btn := range buttons {
		for _, idx := range btn {
			if idx > maxLight {

				maxLight = idx
			}
		}
	}

	numLights := maxLight + 1
	numButtons := len(buttons)

	target := make([]int, numLights)
	for i, ch := range patternStr {
		if ch == '#' {
			target[i] = 1
		} else {
			target[i] = 0
		}
	}

	matrix := make([][]int, numLights)
	for i := 0; i < numLights; i++ {
		matrix[i] = make([]int, numButtons+1)

		matrix[i][numButtons] = target[i]
	}

	for j, btn := range buttons {
		for _, lightIdx := range btn {
			matrix[lightIdx][j] = 1
		}
	}

	pivotRow := 0
	pivots := make([]int, numButtons)
	for i := range pivots {
		pivots[i] = -1
	}

	colData := make([]struct {
		isPivot bool
		row     int
	}, numButtons)

	for j := 0; j < numButtons && pivotRow < numLights; j++ {

		sel := -1
		for i := pivotRow; i < numLights; i++ {
			if matrix[i][j] == 1 {
				sel = i
				break
			}
		}

		if sel == -1 {
			colData[j].isPivot = false
			continue
		}

		matrix[pivotRow], matrix[sel] = matrix[sel], matrix[pivotRow]

		pivots[j] = pivotRow
		colData[j].isPivot = true
		colData[j].row = pivotRow

		for i := 0; i < numLights; i++ {
			if i != pivotRow && matrix[i][j] == 1 {

				for k := j; k <= numButtons; k++ {
					matrix[i][k] ^= matrix[pivotRow][k]
				}
			}
		}

		pivotRow++
	}

	for i := pivotRow; i < numLights; i++ {
		if matrix[i][numButtons] == 1 {

			return 0, fmt.Errorf("no solution found for machine")
		}
	}

	var freeVars []int
	for j := 0; j < numButtons; j++ {
		if !colData[j].isPivot {
			freeVars = append(freeVars, j)
		}
	}

	minWeight := math.MaxInt64

	numFree := len(freeVars)

	if numFree > 20 {
		return 0, fmt.Errorf("too many free variables (%d), input likely too hard for brute force", numFree)
	}

	count := 1 << numFree
	for mask := 0; mask < count; mask++ {

		assignment := make([]int, numButtons)

		for k, fIdx := range freeVars {
			if (mask & (1 << k)) != 0 {
				assignment[fIdx] = 1
			} else {
				assignment[fIdx] = 0
			}
		}

		weight := 0

		for j := 0; j < numButtons; j++ {

		}

		for j := numButtons - 1; j >= 0; j-- {
			if !colData[j].isPivot {
				continue
			}

			r := colData[j].row
			val := matrix[r][numButtons]

			for k := j + 1; k < numButtons; k++ {
				if matrix[r][k] == 1 {
					val ^= assignment[k]
				}
			}
			assignment[j] = val
		}

		for _, v := range assignment {
			if v == 1 {
				weight++
			}
		}

		if weight < minWeight {
			minWeight = weight
		}
	}

	return minWeight, nil
}
