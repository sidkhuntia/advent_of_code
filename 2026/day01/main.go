package main

import (
	"cmp"
	"fmt"
	"os"
	"strings"
	"strconv"
	"slices"
)

func main() {
	input, err := os.ReadFile("input/input.txt")

	if err != nil {
		fmt.Println("File reading error", err)
		return
	}

	stringInput := string(input)

	rows := strings.Split(stringInput, "\n")
 
	freq := map[int]int{}

	for _, row := range rows {
		num, err := strconv.Atoi(row)
		if err != nil {
			fmt.Println("Error converting string to int:", err)
			continue
		}
		freq[num] += 1
	}

	pairs := make([][2]int, 0, len(freq))

	for num, count := range freq {
		pairs = append(pairs, [2]int{num, count})
	}


	slices.SortFunc(pairs, func(a, b [2]int) int {
		if a[1] != b[1] {
			return b[1] - a[1]
		}
		return cmp.Compare(a[0], b[0])
	})

	ans := pairs[0][0] * pairs[1][0] * pairs[2][0]
	fmt.Println(ans)

	// ---- PART 2 ----

	slices.Reverse(pairs)

	ans2 := pairs[0][0] * pairs[1][0] * pairs[2][0]
	fmt.Println(ans2)
}