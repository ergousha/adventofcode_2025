package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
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
	totalSum := new(big.Int)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if len(line) < 12 {

			continue
		}

		bestStr := findMaxSubsequence(line, 12)
		val := new(big.Int)
		val.SetString(bestStr, 10)
		totalSum.Add(totalSum, val)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Reading file error: %v", err)
	}

	fmt.Println(totalSum)
}

func findMaxSubsequence(s string, k int) string {
	stack := make([]byte, 0, len(s))
	drop := len(s) - k

	for i := 0; i < len(s); i++ {
		c := s[i]

		for drop > 0 && len(stack) > 0 && stack[len(stack)-1] < c {
			stack = stack[:len(stack)-1]
			drop--
		}
		stack = append(stack, c)
	}

	return string(stack[:k])
}
