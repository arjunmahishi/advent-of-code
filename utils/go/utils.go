package utils

import (
	"io"
	"os"
	"strconv"
	"strings"
)

func ReadInput(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	conts, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.TrimSpace(string(conts)), "\n"), nil
}

func ArraySum(arr []int) int {
	sum := 0
	for _, n := range arr {
		sum += n
	}

	return sum
}

func IntMax(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func IntMin(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func ToInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}

	return n
}

func IntLookup(arr []int) func(int) bool {
	lookup := map[int]bool{}
	for _, n := range arr {
		lookup[n] = true
	}

	return func(n int) bool {
		return lookup[n]
	}
}

func IntPow(a, b int) int {
	if b == 0 {
		return 1
	}

	return a * IntPow(a, b-1)
}
