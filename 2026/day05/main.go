package main

import (
	"fmt"
	"strconv"
	"strings"

	utils "github.com/sidkhuntia/advent_of_code/utils"
)

func main() {
	input, err := utils.ReadFileIntoString("input/input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	ops := parse(input)
	// fmt.Println(ops)

	part1Result := utils.TimeFuncNs("part1", func() int { return part1(ops) })
	fmt.Printf("Part 1 Result: %d\n", part1Result)
	fmt.Println("-------------")
	part2Result := utils.TimeFuncNs("part2", func() int { return part2(ops) })
	fmt.Printf("Part 2 Result: %d\n", part2Result)
}

func part1(ops []string) int {

	values := make(map[int]int)
	ans := 0
	calc(0, 0, ops, values)

	for k := range values {
		ans += k
	}

	return ans
}

func part2(ops []string) int {

	values := make(map[int]int)
	ans := 0
	calc2(0, 0, ops, values)

	for k := range values {
		ans += k
	}

	return ans
}

func calc(ans, opcount int, ops []string, values map[int]int) {
	if opcount == 3 {
		values[ans]++
		return
	}
	for i := range ops {
		// ans = apply(ans, ops[i])
		calc(apply(ans, ops[i]), opcount+1, ops, values)
	}

}

func calc2(ans, opcount int, ops []string, values map[int]int) {
	values[ans]++
	for i := range ops {
		a := apply(ans, ops[i])
		if len(strconv.Itoa(a)) > 4 || a == ans || values[a] != 0{
			continue
		}
		calc2(a, opcount+1, ops, values)
	}

}

func apply(ans int, op string) int {
	switch {
	case len(op) == 1:
		s := strconv.Itoa(ans)
		if ans != 0 {
			s += op
		} else {
			s = op
		}
		return utils.ParseInt(s)
	case op[0] == '*':
		ans *= utils.ParseInt(op[1:])
		return ans
	case op[0] == '/':
		ans /= utils.ParseInt(op[1:])
		return ans
	case op == "bksp":
		s := strconv.Itoa(ans)
		return utils.ParseInt(s[:len(s)-1])
	case op == "oct":
		return utils.ParseInt(strconv.FormatInt(int64(ans), 8))
	default:
		a := op[0]
		b := op[len(op)-1]
		bs := []byte(strconv.Itoa(ans))
		for i := range bs {
			if bs[i] == a {
				bs[i] = b
			}
		}
		return utils.ParseInt(string(bs))
	}
}

func parse(input string) []string {
	ops := strings.FieldsFunc(input, func(r rune) bool {
		return r == ' '
	})
	fmt.Println(ops)

	for i, op := range ops {
		ops[i] = op[1 : len(op)-1]
	}

	return ops
}
