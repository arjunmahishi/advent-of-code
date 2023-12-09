package main

import (
	"strings"

	utils "github.com/arjunmahishi/advent-of-code/utils/go"
)

// Card 1: 41 48 83 86 17 | 83 86  6 31 17  9 48 53
// Card 2: 13 32 20 16 61 | 61 30 68 82 17 32 24 19
// Card 3:  1 21 53 59 44 | 69 82 63 72 16 21 14  1
// Card 4: 41 92 73 84 69 | 59 84 76 51 58  5 54 83
// Card 5: 87 83 26 28 32 | 88 30 70 12 93 22 82 36
// Card 6: 31 18 13 56 72 | 74 77 10 23 35 67 36 11

func parseInput(row string) (int, []int, []int) {
	row = strings.TrimPrefix(row, "Card ")
	colonSplit := strings.Split(row, ": ")

	pipeSplit := strings.Split(colonSplit[1], " | ")
	winningList := []int{}
	myList := []int{}

	for _, num := range strings.Split(strings.TrimSpace(pipeSplit[0]), " ") {
		if num == "" {
			continue
		}

		winningList = append(winningList, utils.ToInt(num))
	}

	for _, num := range strings.Split(strings.TrimSpace(pipeSplit[1]), " ") {
		if num == "" {
			continue
		}

		myList = append(myList, utils.ToInt(num))
	}

	return utils.ToInt(colonSplit[0]), winningList, myList
}

func part1(inp []string) int {
	sum := 0

	for _, row := range inp {
		_, winningList, myList := parseInput(row)
		isWinning := utils.IntLookup(winningList)
		score := 0

		for _, n := range myList {
			if isWinning(n) {
				if newScore := score * 2; newScore > 0 {
					score = newScore
					continue
				}

				score = 1
			}
		}

		sum += score
	}

	return sum
}
