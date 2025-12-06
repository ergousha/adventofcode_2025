package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {

	content, err := os.ReadFile("day2/input.txt")
	if err != nil {
		content, err = os.ReadFile("input.txt")
	}
	if err != nil {
		log.Fatalf("Failed to read input file: %v", err)
	}

	trimmed := strings.TrimSpace(string(content))
	if trimmed == "" {
		fmt.Println(0)
		return
	}

	ranges := strings.Split(trimmed, ",")
	var totalSum int64

	for _, rangeStr := range ranges {
		bounds := strings.Split(rangeStr, "-")
		if len(bounds) != 2 {
			continue
		}

		start, err1 := strconv.Atoi(bounds[0])
		end, err2 := strconv.Atoi(bounds[1])

		if err1 != nil || err2 != nil {
			log.Fatalf("Invalid range: %s", rangeStr)
		}

		if start > end {
			continue
		}

		for id := start; id <= end; id++ {
			if isInvalid(id) {
				totalSum += int64(id)
			}
		}
	}

	fmt.Println(totalSum)
}

func isInvalid(n int) bool {
	s := strconv.Itoa(n)
	length := len(s)

	for d := 1; d <= length/2; d++ {
		if length%d == 0 {
			block := s[:d]
			reps := length / d
			if strings.Repeat(block, reps) == s {
				return true
			}
		}
	}
	return false
}
