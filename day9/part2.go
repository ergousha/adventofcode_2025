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

type Point struct {
	x, y int
}

type Edge struct {
	p1, p2 Point
}

type Candidate struct {
	i, j int
	area int
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	file, err := os.Open("day9/input.txt")
	if err != nil {
		log.Fatalf("failed to open input file: %v", err)
	}
	defer file.Close()

	var poly []Point
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			continue
		}
		x, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		y, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 == nil && err2 == nil {
			poly = append(poly, Point{x, y})
		}
	}

	n := len(poly)
	if n < 4 {

		fmt.Println(0)
		return
	}

	var edges []Edge
	for i := 0; i < n; i++ {
		p1 := poly[i]
		p2 := poly[(i+1)%n]
		edges = append(edges, Edge{p1, p2})
	}

	count := 0
	candidates := make([]Candidate, 0, n*n/2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			p1 := poly[i]
			p2 := poly[j]
			if p1.x == p2.x || p1.y == p2.y {
				continue
			}
			w := abs(p1.x-p2.x) + 1
			h := abs(p1.y-p2.y) + 1
			area := w * h
			candidates = append(candidates, Candidate{i, j, area})
			count++
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].area > candidates[j].area
	})

	for _, cand := range candidates {
		p1 := poly[cand.i]
		p2 := poly[cand.j]

		minX := min(p1.x, p2.x)
		maxX := max(p1.x, p2.x)
		minY := min(p1.y, p2.y)
		maxY := max(p1.y, p2.y)

		if isRectInside(minX, maxX, minY, maxY, edges) {
			fmt.Println(cand.area)
			return
		}
	}

	fmt.Println(0)
}

func isRectInside(minX, maxX, minY, maxY int, edges []Edge) bool {

	testX := float64(minX) + 0.5
	testY := float64(minY) + 0.5

	inside := false
	for _, e := range edges {

		if e.p1.x == e.p2.x {
			vx := float64(e.p1.x)
			if vx > testX {
				y1 := float64(e.p1.y)
				y2 := float64(e.p2.y)

				if (y1 < testY && y2 > testY) || (y2 < testY && y1 > testY) {
					inside = !inside
				}
			}
		}
	}

	if !inside {
		return false
	}

	for _, e := range edges {
		if e.p1.x == e.p2.x {
			ex := e.p1.x
			if ex > minX && ex < maxX {

				ey1 := min(e.p1.y, e.p2.y)
				ey2 := max(e.p1.y, e.p2.y)

				overlapStart := max(ey1, minY)
				overlapEnd := min(ey2, maxY)
				if overlapStart < overlapEnd {
					return false
				}
			}
		} else {
			ey := e.p1.y
			if ey > minY && ey < maxY {

				ex1 := min(e.p1.x, e.p2.x)
				ex2 := max(e.p1.x, e.p2.x)
				overlapStart := max(ex1, minX)
				overlapEnd := min(ex2, maxX)
				if overlapStart < overlapEnd {
					return false
				}
			}
		}
	}

	return true
}
