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

	count := countPaths("you", "out", adj)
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

var memo = make(map[string]int)

func countPaths(start, end string, adj map[string][]string) int {
	visited := make(map[string]bool)
	res, _ := dfs(start, end, adj, visited)
	return res
}

func dfs(u, target string, adj map[string][]string, visited map[string]bool) (int, bool) {
	if u == target {
		return 1, true
	}

	if val, ok := memo[u]; ok {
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

			val, childClean := dfs(v, target, adj, visited)
			totalPaths += val

			if !childClean {
				isClean = false
			}
		}
	}

	visited[u] = false

	if isClean {
		memo[u] = totalPaths
	}

	return totalPaths, isClean
}
