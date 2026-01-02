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

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	file, err := os.Open("day9/input.txt")
	if err != nil {
		log.Fatalf("failed to open input file: %v", err)
	}
	defer file.Close()

	var points []Point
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
		if err1 != nil || err2 != nil {
			continue
		}
		points = append(points, Point{x, y})
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("scanner error: %v", err)
	}

	if len(points) < 2 {
		fmt.Println(0)
		return
	}

	candidates := make(map[Point]bool)

	p := make([]Point, len(points))
	copy(p, points)
	sort.Slice(p, func(i, j int) bool {
		if p[i].x != p[j].x {
			return p[i].x < p[j].x
		}
		return p[i].y < p[j].y
	})
	minY := int(^uint(0) >> 1)
	for _, pt := range p {
		if pt.y < minY {
			candidates[pt] = true
			minY = pt.y
		}
	}

	copy(p, points)
	sort.Slice(p, func(i, j int) bool {
		if p[i].x != p[j].x {
			return p[i].x < p[j].x
		}
		return p[i].y > p[j].y
	})
	maxY := -int(^uint(0)>>1) - 1
	for _, pt := range p {
		if pt.y > maxY {
			candidates[pt] = true
			maxY = pt.y
		}
	}

	copy(p, points)
	sort.Slice(p, func(i, j int) bool {
		if p[i].x != p[j].x {
			return p[i].x > p[j].x
		}
		return p[i].y < p[j].y
	})
	minY = int(^uint(0) >> 1)
	for _, pt := range p {
		if pt.y < minY {
			candidates[pt] = true
			minY = pt.y
		}
	}

	copy(p, points)
	sort.Slice(p, func(i, j int) bool {
		if p[i].x != p[j].x {
			return p[i].x > p[j].x
		}
		return p[i].y > p[j].y
	})
	maxY = -int(^uint(0)>>1) - 1
	for _, pt := range p {
		if pt.y > maxY {
			candidates[pt] = true
			maxY = pt.y
		}
	}

	finalPoints := make([]Point, 0, len(candidates))
	for pt := range candidates {
		finalPoints = append(finalPoints, pt)
	}

	maxArea := 0
	for i := 0; i < len(finalPoints); i++ {
		for j := i + 1; j < len(finalPoints); j++ {
			p1 := finalPoints[i]
			p2 := finalPoints[j]
			w := abs(p1.x-p2.x) + 1
			h := abs(p1.y-p2.y) + 1
			area := w * h
			if area > maxArea {
				maxArea = area
			}
		}
	}

	fmt.Println(maxArea)
}
