package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Point struct {
	X, Y, Z int
}

type Edge struct {
	U, V int
	Dist float64
}

type UnionFind struct {
	parent []int
	size   []int
	count  int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}
	return &UnionFind{parent: parent, size: size, count: n}
}

func (uf *UnionFind) Find(i int) int {
	if uf.parent[i] != i {
		uf.parent[i] = uf.Find(uf.parent[i])
	}
	return uf.parent[i]
}

func (uf *UnionFind) Union(i, j int) bool {
	rootI := uf.Find(i)
	rootJ := uf.Find(j)

	if rootI != rootJ {

		if uf.size[rootI] < uf.size[rootJ] {
			uf.parent[rootI] = rootJ
			uf.size[rootJ] += uf.size[rootI]
		} else {
			uf.parent[rootJ] = rootI
			uf.size[rootI] += uf.size[rootJ]
		}
		uf.count--
		return true
	}
	return false
}

func (uf *UnionFind) Count() int {
	return uf.count
}

func main() {

	file, err := os.Open("day8/input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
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
		if len(parts) != 3 {
			continue
		}
		x, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		y, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		z, _ := strconv.Atoi(strings.TrimSpace(parts[2]))
		points = append(points, Point{X: x, Y: y, Z: z})
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	n := len(points)
	if n < 2 {
		fmt.Println("0")
		return
	}

	edges := make([]Edge, 0, n*(n-1)/2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			d := distance(points[i], points[j])
			edges = append(edges, Edge{U: i, V: j, Dist: d})
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		return edges[i].Dist < edges[j].Dist
	})

	uf := NewUnionFind(n)
	var finalEdge Edge
	connected := false

	for _, edge := range edges {
		if uf.Union(edge.U, edge.V) {
			if uf.Count() == 1 {
				finalEdge = edge
				connected = true
				break
			}
		}
	}

	if connected {
		p1 := points[finalEdge.U]
		p2 := points[finalEdge.V]

		fmt.Println(p1.X * p2.X)
	} else {

		fmt.Fprintln(os.Stderr, "Graph did not become fully connected")
		os.Exit(1)
	}
}

func distance(p1, p2 Point) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	dz := float64(p1.Z - p2.Z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}
