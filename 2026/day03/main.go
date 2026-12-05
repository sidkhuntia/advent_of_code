package main

import (
	"fmt"

	utils "github.com/sidkhuntia/advent_of_code/utils"
)

func main() {
	input, err := utils.ReadFileIntoString("input/input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	grid := utils.SplitLines(input)
	// fmt.Println(grid)


	part1Result := utils.TimeFuncNs("part1", func() int { return part1(grid) })
	fmt.Printf("Part 1 Result: %d\n", part1Result)
	fmt.Println("-------------")
    part2Result := utils.TimeFuncNs("part2", func() int { return part2(grid) })
	fmt.Printf("Part 2 Result: %d\n", part2Result + part1Result)
}

func part1(grid []string) int {
	width:=  len(grid[0])
	height := len(grid)
	ans := 0
	for h := range height -1 {
		for i := range width-1 {
			for j:= i + 1; j < width; j++ {
				if check(grid,h, i, j ) && check(grid, h + (j - i), i, j ) {
					ans ++
				}
			}
		}
	}
	return ans
}

func part2(grid []string) int {
    width:=  len(grid[0])
	height := len(grid)
	ans := 0

	for h:= range height - 1 {
		for p := h + 1; p < height; p++ {
			for i := range width-1 {
				for j:= i + 1; j < width; j++ {
					a := j - i
					b := p - h
					if (check2(grid, p, j) && check2(grid, h, i)) {


						if check2(grid, p + a, j - b) && check2(grid, h + a, i - b){
							ans ++ 
						}
					}

				}
			}
		}
	}

	return ans
}

func check(grid []string, j , a, b int) bool{
	if (j >= len(grid))  || a <0 || b <0 {
		return false;
	}
	return grid[j][a] == '#' && grid[j][b] == '#'
}


func check2(grid []string, a, b int) bool{

	if (a >= len(grid) || b < 0 ) {
		return false

	}
	// fmt.Println(a, b)

	return grid[a][b] == '#'
}

