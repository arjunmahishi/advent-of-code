package main

import (
	utils "github.com/arjunmahishi/advent-of-code/utils/go"
)

type Score struct {
	counts map[int]int
}

var score = &Score{}

func (s *Score) init(cardCount int) {
	s.counts = make(map[int]int)

	for i := 1; i <= cardCount; i++ {
		s.counts[i] = 1
	}
}

func (s *Score) add(currNum, matches int) {
	currCount, ok := s.counts[currNum]
	if !ok {
		currCount = 1
	}

	for i := currNum + 1; i <= currNum+matches; i++ {
		if _, ok := s.counts[i]; !ok {
			s.counts[i] = 0
		}

		s.counts[i] += currCount
	}
}

func (s *Score) print() {
	for key, val := range s.counts {
		println(key, ": ", val)
	}
}

func (s *Score) sum() int {
	sum := 0

	for _, value := range s.counts {
		sum += value
	}

	return sum
}

func part2(inp []string) int {
	score.init(len(inp))

	for _, row := range inp {
		n, winning, myList := parseInput(row)
		isWinning := utils.IntLookup(winning)
		matches := 0

		for _, m := range myList {
			if isWinning(m) {
				matches++
			}
		}

		score.add(n, matches)
	}

	return score.sum()
}
