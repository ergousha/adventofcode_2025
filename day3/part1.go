package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	path := "day3/input.txt"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path = "input.txt"
	}

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open input file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var totalSum int64

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) < 2 {

			continue
		}

		maxLineVal := -1

		for i := 0; i < len(line)-1; i++ {
			for j := i + 1; j < len(line); j++ {
				d1 := int(line[i] - '0')
				d2 := int(line[j] - '0')

				val := d1*10 + d2
				if val > maxLineVal {
					maxLineVal = val
				}

				if maxLineVal == 99 {
					break
				}
			}
			if maxLineVal == 99 {
				break
			}
		}

		if maxLineVal != -1 {
			totalSum += int64(maxLineVal)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Scanner error: %v", err)
	}

	fmt.Println(totalSum)
}
