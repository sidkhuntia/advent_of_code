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
func bfsLen(grid [][]int, start, blocked int) int {
	dist := make([]int, len(grid))
	for i := range dist {
		dist[i] = -1
	}
	dist[blocked] = 0
	q := []int{start}

	for len(q) > 0 {
		n := q[0]
		q = q[1:]

		if len(grid[n]) == 2 {
			return dist[n]
		}
		for _, c := range grid[n] {
			if dist[c] == -1 {
				dist[c] = dist[n] + 1
				q = append(q, c)
			}
		}
	}
	return -1
}
func bfsLen2(grid [][]int, start, target int) int {
	dist := make([]int, len(grid))
	for i := range dist {
		dist[i] = -1
	}
	dist[start] = 0
	q := []int{start}

	for len(q) > 0 {
		n := q[0]
		if n == target{
			return dist[n]
		}
		q = q[1:]
		for _, c := range grid[n] {
			if dist[c] == -1 {
				dist[c] = dist[n] + 1
				q = append(q, c)
			}
		}
	}
	return -1
}

func part1(grid [][]int) int {

	for i, ends := range grid {

		if len(ends) == 4 {

			a := bfsLen(grid, grid[i][0], i) + 1
			b := bfsLen(grid, grid[i][1], i) + 1
			c := bfsLen(grid, grid[i][2], i) + 1
			d := bfsLen(grid, grid[i][3], i) + 1
			if a == b && a == c && a == d {
				return i
			}
		}
	}
	return 0
}

func part2(grid [][]int) int {

	ans := 0
	ad := bfsLen2(grid, 1, 2026)
	bd := bfsLen2(grid, 2, 2026)
	cd := bfsLen2(grid, 3, 2026)

	fmt.Printf("%v %v %v\n", ad,bd,cd)
	return ans
}
