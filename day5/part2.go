package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Range struct {
	Start int
	End   int
}

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatalf("Failed to open input.txt: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var ranges []Range

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			break
		}

		parts := strings.Split(line, "-")
		if len(parts) != 2 {
			log.Printf("Warning: Invalid range format ignored: %s", line)
			continue
		}
		start, err1 := strconv.Atoi(parts[0])
		end, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			log.Printf("Warning: Non-integer values in range ignored: %s", line)
			continue
		}
		ranges = append(ranges, Range{Start: start, End: end})
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].Start < ranges[j].Start
	})

	var merged []Range
	if len(ranges) > 0 {
		current := ranges[0]
		for _, next := range ranges[1:] {

			if next.Start <= current.End+1 {
				if next.End > current.End {
					current.End = next.End
				}
			} else {
				merged = append(merged, current)
				current = next
			}
		}
		merged = append(merged, current)
	}

	totalCount := 0
	for _, r := range merged {

		totalCount += (r.End - r.Start + 1)
	}

	fmt.Println(totalCount)
}
