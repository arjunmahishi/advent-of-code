package main

import (
	"fmt"
	"strconv"
	"strings"

	utils "github.com/arjunmahishi/advent-of-code/utils/go"
)

type span struct {
	start int
	len   int
	value int
}

type symbol struct {
	value string
	row   int
	col   int
}

func (s symbol) String() string {
	return fmt.Sprintf("%s at (%d, %d)", s.value, s.row, s.col)
}

func (s span) isPartNumber(
	prevRow, nextRow, currRow []string, currRowIdx int,
) ([]symbol, bool) {
	var (
		start   = utils.IntMax(s.start-1, 0)
		end     = utils.IntMin(s.len+s.start, len(prevRow)-1)
		result  = false
		symbols = []symbol{}
	)

	for i := start; i <= end; i++ {
		if _, err := strconv.Atoi(prevRow[i]); err != nil &&
			prevRow[i] != "." {
			result = true

			symbols = append(symbols, symbol{
				value: prevRow[i],
				row:   currRowIdx - 1,
				col:   i,
			})
		}

		if _, err := strconv.Atoi(nextRow[i]); err != nil &&
			nextRow[i] != "." {
			result = true

			symbols = append(symbols, symbol{
				value: nextRow[i],
				row:   currRowIdx + 1,
				col:   i,
			})
		}
	}

	if s.start != start && currRow[start] != "." {
		result = true

		symbols = append(symbols, symbol{
			value: currRow[start],
			row:   currRowIdx,
			col:   start,
		})
	}

	if s.start+(s.len-1) != end && currRow[end] != "." {
		result = true

		symbols = append(symbols, symbol{
			value: currRow[end],
			row:   currRowIdx,
			col:   end,
		})
	}

	return symbols, result
}

func fakeRow(n int) []string {
	arr := []string{}
	for i := 0; i < n; i++ {
		arr = append(arr, ".")
	}

	return arr
}

func getNumberSpans(row []string) []span {
	spans := []span{}
	var currSpan *span
	for i, col := range row {
		if n, err := strconv.Atoi(col); err == nil {
			if currSpan == nil {
				currSpan = &span{start: i, len: 1, value: n}
				continue
			}

			currSpan.len++
			currSpan.value = (currSpan.value * 10) + n
			continue
		}

		if currSpan != nil {
			spans = append(spans, *currSpan)
			currSpan = nil
		}
	}

	if currSpan != nil {
		spans = append(spans, *currSpan)
	}

	return spans
}

func part1(inp []string) int {
	matrix := [][]string{}
	sum := 0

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
			if _, ok := sp.isPartNumber(prevRow, nextRow, row, ri); ok {
				sum += sp.value
			}
		}
	}

	return sum
}
