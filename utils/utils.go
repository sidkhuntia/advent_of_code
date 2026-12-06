package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func ReadFileIntoString(filepath string) (string, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(content)), nil
}

func ParseInt(s string) int {
	if(s == ""){
		return 0
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func SplitLines(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == '\n' || r == '\r'
	})
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func MinInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func GCD(a, b int) int {
	for b != 0 {
		t := b
		b = a % b
		a = t
	}
	return a
}
func GCD64(a, b int64) int64 {
	for b != 0 {
		t := b
		b = a % b
		a = t
	}
	return a
}

func AbsInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

//	part1Result := utils.TimeFuncNs("part1", func() int { return part1(input) })
func TimeFuncNs[T any](name string, fn func() T) T {
	start := time.Now()
	result := fn()
	fmt.Printf("%s took %d ns\n", name, time.Since(start).Nanoseconds())
	return result
}
