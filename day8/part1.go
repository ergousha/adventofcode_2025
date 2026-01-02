package main

import (
	"bufio"
	"container/heap"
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

type EdgeMaxHeap []Edge

func (h EdgeMaxHeap) Len() int           { return len(h) }
func (h EdgeMaxHeap) Less(i, j int) bool { return h[i].Dist > h[j].Dist }
func (h EdgeMaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *EdgeMaxHeap) Push(x interface{}) {
	*h = append(*h, x.(Edge))
}

func (h *EdgeMaxHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}
	return &UnionFind{parent: parent, size: size}
}

func (uf *UnionFind) Find(i int) int {
	if uf.parent[i] != i {
		uf.parent[i] = uf.Find(uf.parent[i])
	}
	return uf.parent[i]
}

func (uf *UnionFind) Union(i, j int) {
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
	}
}

func (uf *UnionFind) GetComponentSizes() []int {
	sizeMap := make(map[int]int)
	for i := range uf.parent {
		root := uf.Find(i)
		sizeMap[root] = uf.size[root]
	}

	sizes := make([]int, 0, len(sizeMap))
	for _, s := range sizeMap {
		sizes = append(sizes, s)
	}
	return sizes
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
	if n == 0 {
		fmt.Println("0")
		return
	}

	const limit = 1000
	h := &EdgeMaxHeap{}
	heap.Init(h)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dist := distance(points[i], points[j])

			if h.Len() < limit {
				heap.Push(h, Edge{U: i, V: j, Dist: dist})
			} else {
				if dist < (*h)[0].Dist {
					heap.Pop(h)
					heap.Push(h, Edge{U: i, V: j, Dist: dist})
				}
			}
		}
	}

	uf := NewUnionFind(n)
	for _, edge := range *h {
		uf.Union(edge.U, edge.V)
	}

	sizes := uf.GetComponentSizes()

	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))

	result := 1
	count := 0
	for _, size := range sizes {
		result *= size
		count++
		if count == 3 {
			break
		}
	}

	fmt.Println(result)
}

func distance(p1, p2 Point) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	dz := float64(p1.Z - p2.Z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}
