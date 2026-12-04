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

	part1Result := part1(input)
	fmt.Printf("Part 1 Result: %d\n", part1Result)

	part2Result := part2(input)
	fmt.Printf("Part 2 Result: %d\n", part2Result)
}

func part1(input string) int {
	currentColor := 'r'
	distance := 0

	const pattern string = "roygbv"
	const plen int = len(pattern)

	indexMap := make(map[rune]int)
	for i, char := range pattern {
		indexMap[char] = i
	}

	for _, char := range input {
		if char == currentColor {
			distance+= plen
		} else {
			diff := (indexMap[char] - indexMap[currentColor] + plen) % plen
			distance += diff
			currentColor = char
		}
	}

	return distance
}

func part2(input string) int {
	currentColor := 'r'
	distance := 0

	const pattern string = "roygbv"
	const plen int = len(pattern)

	indexMap := make(map[rune]int)
	for i, char := range pattern {
		indexMap[char] = i
	}

	freq := make(map[rune]int)
	for _, char := range input {
		freq[char]++
	}
	freq['r']++

	order := []rune{'r', 'v', 'b', 'g', 'y', 'o'}

	for _, char := range order {
		if freq[char] != 0 {
			if (currentColor != char){
				diff := (indexMap[char] - indexMap[currentColor] + plen) % plen
				distance += diff
			} 
			distance += (freq[char] - 1)  * plen
			currentColor = char
		}

	}
	return distance
}