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
	r, c int
}

type Shape struct {
	id       int
	variants [][]Point
	area     int
}

type Region struct {
	w, h   int
	counts []int
}

func main() {

	path := "day12/input.txt"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path = "input.txt"
	}

	shapes, regions, err := parseInput(path)
	if err != nil {
		log.Fatalf("Failed to parse input: %v", err)
	}

	totalSolvable := 0
	for _, reg := range regions {
		if solve(reg, shapes) {
			totalSolvable++
		}
	}

	fmt.Println(totalSolvable)
}

func parseInput(path string) ([]Shape, []Region, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var shapes []Shape
	var regions []Region

	currentShapeID := -1
	var currentShapeRows []string

	finishShape := func() {
		if currentShapeID != -1 && len(currentShapeRows) > 0 {
			s := parseShape(currentShapeID, currentShapeRows)
			shapes = append(shapes, s)
		}
		currentShapeID = -1
		currentShapeRows = nil
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			finishShape()
			continue
		}

		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			prefix := parts[0]
			content := parts[1]

			if strings.Contains(prefix, "x") {
				finishShape()

				dimParts := strings.Split(prefix, "x")
				w, _ := strconv.Atoi(dimParts[0])
				h, _ := strconv.Atoi(dimParts[1])

				cntStrs := strings.Fields(content)
				var counts []int
				for _, cs := range cntStrs {
					c, _ := strconv.Atoi(cs)
					counts = append(counts, c)
				}
				regions = append(regions, Region{w, h, counts})
			} else {

				finishShape()
				id, _ := strconv.Atoi(strings.TrimSpace(prefix))
				currentShapeID = id
			}
		} else {

			if currentShapeID != -1 {
				currentShapeRows = append(currentShapeRows, line)
			}
		}
	}
	finishShape()

	sort.Slice(shapes, func(i, j int) bool { return shapes[i].id < shapes[j].id })

	return shapes, regions, scanner.Err()
}

func parseShape(id int, rows []string) Shape {
	var points []Point
	for r, row := range rows {
		for c, ch := range row {
			if ch == '#' {
				points = append(points, Point{r, c})
			}
		}
	}
	variants := generateVariants(points)
	return Shape{
		id:       id,
		variants: variants,
		area:     len(points),
	}
}

func generateVariants(base []Point) [][]Point {
	transforms := []func(Point) Point{
		func(p Point) Point { return Point{p.r, p.c} },
		func(p Point) Point { return Point{p.c, -p.r} },
		func(p Point) Point { return Point{-p.r, -p.c} },
		func(p Point) Point { return Point{-p.c, p.r} },
		func(p Point) Point { return Point{p.r, -p.c} },
		func(p Point) Point { return Point{p.c, p.r} },
		func(p Point) Point { return Point{-p.r, p.c} },
		func(p Point) Point { return Point{-p.c, -p.r} },
	}

	unique := make(map[string][]Point)
	var result [][]Point

	for _, tr := range transforms {
		var current []Point
		minR, minC := 1000000, 1000000
		for _, p := range base {
			tp := tr(p)
			if tp.r < minR {
				minR = tp.r
			}
			if tp.c < minC {
				minC = tp.c
			}
			current = append(current, tp)
		}

		for i := range current {
			current[i].r -= minR
			current[i].c -= minC
		}

		sort.Slice(current, func(i, j int) bool {
			if current[i].r != current[j].r {
				return current[i].r < current[j].r
			}
			return current[i].c < current[j].c
		})

		var sb strings.Builder
		for _, p := range current {
			fmt.Fprintf(&sb, "%d,%d|", p.r, p.c)
		}
		key := sb.String()

		if _, exists := unique[key]; !exists {
			unique[key] = current
			result = append(result, current)
		}
	}
	return result
}

type Task struct {
	shapeIdx int
	count    int
	area     int
}

func solve(reg Region, shapes []Shape) bool {
	var tasks []Task
	totalArea := 0
	for i, cnt := range reg.counts {
		if i < len(shapes) && cnt > 0 {
			tasks = append(tasks, Task{i, cnt, shapes[i].area})
			totalArea += shapes[i].area * cnt
		}
	}

	if totalArea > reg.w*reg.h {
		return false
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].area > tasks[j].area
	})

	grid := make([][]bool, reg.h)
	for i := range grid {
		grid[i] = make([]bool, reg.w)
	}

	var dfs func(taskIdx int, countRem int, lastPos int) bool

	dfs = func(taskIdx int, countRem int, lastPos int) bool {
		if taskIdx >= len(tasks) {
			return true
		}
		if countRem == 0 {
			nextTaskIdx := taskIdx + 1
			if nextTaskIdx >= len(tasks) {
				return true
			}
			return dfs(nextTaskIdx, tasks[nextTaskIdx].count, 0)
		}

		variants := shapes[tasks[taskIdx].shapeIdx].variants
		maxPos := reg.w * reg.h

		for pos := lastPos; pos < maxPos; pos++ {
			r := pos / reg.w
			c := pos % reg.w

			for _, variant := range variants {
				canFit := true
				for _, p := range variant {
					rr, cc := r+p.r, c+p.c
					if rr >= reg.h || cc >= reg.w || grid[rr][cc] {
						canFit = false
						break
					}
				}

				if canFit {
					for _, p := range variant {
						grid[r+p.r][c+p.c] = true
					}

					if dfs(taskIdx, countRem-1, pos+1) {
						return true
					}

					for _, p := range variant {
						grid[r+p.r][c+p.c] = false
					}
				}
			}
		}
		return false
	}

	if len(tasks) == 0 {
		return true
	}
	return dfs(0, tasks[0].count, 0)
}
