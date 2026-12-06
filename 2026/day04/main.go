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

	barcodes := utils.SplitLines(input)
	line := strings.ReplaceAll(input, "\n", "")
	barcode := []string{line}
	part1Result := utils.TimeFuncNs("part1", func() int { return part1(barcodes) })
	fmt.Printf("Part 1 Result: %d\n", part1Result)
	fmt.Println("-------------")
	part2Result := utils.TimeFuncNs("part2", func() int { return part1(barcode) })
	fmt.Printf("Part 2 Result: %d\n", part2Result)
}

func part1(barcodes []string) int {
	// blen := len(barcodes[0])
	ans := 0

	for _, code := range barcodes {
		//fmt.Printf("code: %v index: %v\n", code, i)
		ans += find(code)
		// fmt.Println(ans)
	}

	return ans
}

func part2(barcodes []string) int {
	ans := 0

	return ans
}

func find(code string) int {
	for l := 1; l <= len(code); l++ {
		if check(code, l) {
			return l
		}
	}
	return len(code)
}

func check(code string, p int) bool {
	temp := make([]byte, p)
	for i := 0; i < len(code); i++ {
		c := code[i]
		if c == '?' {
			continue
		}
		j := i % p
		if temp[j] == 0 {
			temp[j] = c
		} else if temp[j] != c {
			return false
		}

	}

	return true
}
