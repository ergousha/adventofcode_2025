package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	path := "day11/input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	} else if _, err := os.Stat(path); os.IsNotExist(err) {
		if _, err := os.Stat("input.txt"); err == nil {
			path = "input.txt"
		}
	}

	adj, err := parseInput(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	count := countPathsPart2("svr", "out", adj)
	fmt.Println(count)
}

func parseInput(filename string) (map[string][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	adj := make(map[string][]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}
		src := strings.TrimSpace(parts[0])
		targetsStr := strings.TrimSpace(parts[1])
		if targetsStr == "" {
			continue
		}
		targets := strings.Fields(targetsStr)
		adj[src] = targets
	}
	return adj, scanner.Err()
}

type memoKey struct {
	u      string
	hasDac bool
	hasFft bool
}

var memo = make(map[memoKey]int)

func countPathsPart2(start, end string, adj map[string][]string) int {
	visited := make(map[string]bool)

	memo = make(map[memoKey]int)
	res, _ := dfs(start, end, false, false, adj, visited)
	return res
}

func dfs(u, target string, hasDac, hasFft bool, adj map[string][]string, visited map[string]bool) (int, bool) {

	if u == "dac" {
		hasDac = true
	}
	if u == "fft" {
		hasFft = true
	}

	if u == target {
		if hasDac && hasFft {
			return 1, true
		}
		return 0, true
	}

	k := memoKey{u, hasDac, hasFft}
	if val, ok := memo[k]; ok {
		return val, true
	}

	visited[u] = true
	totalPaths := 0
	isClean := true

	if neighbors, ok := adj[u]; ok {
		for _, v := range neighbors {
			if visited[v] {

				isClean = false
				continue
			}

			val, childClean := dfs(v, target, hasDac, hasFft, adj, visited)
			totalPaths += val

			if !childClean {
				isClean = false
			}
		}
	}

	visited[u] = false

	if isClean {
		memo[k] = totalPaths
	}

	return totalPaths, isClean
}
