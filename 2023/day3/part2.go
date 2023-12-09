package main

import (
	"strings"
)

var symbolLookup = map[string][]span{} // symbol.String : []spans

func registerGears(syms []symbol, s span) {
	for _, sym := range syms {
		if sym.value != "*" {
			continue
		}

		if _, ok := symbolLookup[sym.String()]; !ok {
			symbolLookup[sym.String()] = []span{}
		}

		symbolLookup[sym.String()] = append(symbolLookup[sym.String()], s)
	}
}

func part2(inp []string) int {
	matrix := [][]string{}

	for _, row := range inp {
		matrix = append(matrix, strings.Split(row, ""))
	}

	for ri, row := range matrix {
		prevRow := fakeRow(len(row))
		if ri > 0 {
			prevRow = matrix[ri-1]
		}

		nextRow := fakeRow(len(row))
		if ri < len(matrix)-1 {
			nextRow = matrix[ri+1]
		}

		for _, sp := range getNumberSpans(row) {
			if sym, ok := sp.isPartNumber(prevRow, nextRow, row, ri); ok {
				registerGears(sym, sp)
			}
		}
	}

	sum := 0
	for _, spans := range symbolLookup {
		if len(spans) != 2 {
			continue
		}

		mul := 1
		for _, sp := range spans {
			mul *= sp.value
		}

		sum += mul
	}

	return sum
}
