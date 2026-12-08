package main

import (
	"fmt"
	"strings"

	utils "github.com/sidkhuntia/advent_of_code/utils"
)

func main() {
	input, err := utils.ReadFileIntoString("input/input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	edges := utils.SplitLines(input)
	grid := buildGraph(edges)

	part1Result := utils.TimeFuncNs("part1", func() int { return part1(grid) })
	fmt.Printf("Part 1 Result: %d\n", part1Result)
	fmt.Println("-------------")
	part2Result := utils.TimeFuncNs("part2", func() int { return part2(grid) })
	fmt.Printf("Part 2 Result: %d\n", part2Result)
}
func buildGraph(edges []string) [][]int {
	mp := make(map[int][]int)
	maxi := 1
	for _, edge := range edges {

		parts := strings.FieldsFunc(edge, func(a rune) bool {
			return a == '-'
		})
		start := utils.ParseInt(parts[0])
		maxi = max(maxi, start)
		temp := strings.FieldsFunc(parts[1], func(r rune) bool {
			return r == ','
		})
		ends := make([]int, 0)
		for _, end := range temp {
			e := utils.ParseInt(end)
			ends = append(ends, e)
			maxi = max(maxi, e)

		}
		mp[start] = ends
	}

	grid := make([][]int, maxi+1)

	for k, v := range mp {
		for _, e := range v {
			grid[k] = append(grid[k], e)
			grid[e] = append(grid[e], k)
		}
	}
	return grid

}


func adjacentCorners(grid [][]int) (dA, dB []int, w int) {
	a := -1
	for i, ends := range grid {
		if len(ends) == 2 {
			a = i
			break
		}
	}
	dA = bfsAll(grid, a)
	b := -1
	for i, ends := range grid {
		if len(ends) == 2 && i != a && (b == -1 || dA[i] < dA[b]) {
			b = i
		}
	}
	return dA, bfsAll(grid, b), dA[b]
}

func part1(grid [][]int) int {
	dA, dB, w := adjacentCorners(grid)
	for i := range grid {
		if len(grid[i]) > 0 && dA[i] == w && dB[i] == w {
			return i
		}
	}
	return 0
}

func bfsAll(grid [][]int, start int) []int {
	dist := make([]int, len(grid))
	for i := range dist {
		dist[i] = -1
	}
	dist[start] = 0
	q := []int{start}
	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		for _, c := range grid[n] {
			if dist[c] == -1 {
				dist[c] = dist[n] + 1
				q = append(q, c)
			}
		}
	}
	return dist
}


func part2(grid [][]int) int {
	a := -1
	for i, ends := range grid {
		if len(ends) == 2 {
			a = i
			break
		}
	}
	dA := bfsAll(grid, a)
	b := -1
	for i, ends := range grid {
		if len(ends) == 2 && i != a && (b == -1 || dA[i] < dA[b]) {
			b = i
		}
	}
	dB := bfsAll(grid, b)
	w := dA[b]

	pos := func(v int)[2]int {
		return [2]int{(dA[v] - dB[v] + w) / 2, (dA[v] + dB[v] - w) / 2}
	}

	points := [][2]int {{47,30}, {29,59}, {56,35}}

	for sw := 0; sw<2; sw++{
		for sx:=-1; sx<2; sx+=2{
			for sy:=-1; sy<2; sy+=2 {
				tf := func(pos [2]int) [2]int{
					if sw == 1{
						pos = [2]int{pos[1], pos[0]}
					}
					return [2]int{pos[0] * sx, pos[1]*sy}
				}

				a:= tf(pos(1))

				dx := points[0][0] - a[0] 
				dy := points[0][1] - a[1]

				check := true

				for i := 1; i<3; i++ {
					p := tf(pos(i+1))
					if p[0] + dx != points[i][0] || p[1] + dy != points[i][1]{
						check = false
					}
				}

				if check {
					ans :=tf(pos(2026))
					x := ans[0] + dx 
					y := ans[1] + dy
					fmt.Printf("%v, %v", x,y)
					return 1
				}
			}
		}
	}
	return 1
}
