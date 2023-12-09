package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_getNumberSpans(t *testing.T) {
	tests := []struct {
		row  string
		want []span
	}{
		{
			row: "467..114..",
			want: []span{
				{start: 0, len: 3, value: 467},
				{start: 5, len: 3, value: 114},
			},
		},
		{
			row:  "..........",
			want: []span{},
		},
		{
			row: "100",
			want: []span{
				{start: 0, len: 3, value: 100},
			},
		},
		{
			row:  "",
			want: []span{},
		},
		{
			row: "467....",
			want: []span{
				{start: 0, len: 3, value: 467},
			},
		},
		{
			row: "......467",
			want: []span{
				{start: 6, len: 3, value: 467},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.row, func(t *testing.T) {
			assert.Equal(
				t, tt.want, getNumberSpans(strings.Split(tt.row, "")),
			)
		})
	}
}

func Test_span_isPartNumber(t *testing.T) {
	tests := []struct {
		prevRow      string
		nextRow      string
		currRow      string
		start        int
		len          int
		isPartNumber bool
		symbols      []symbol
	}{
		{
			prevRow:      "..*.......",
			currRow:      "467.......",
			nextRow:      "..........",
			start:        0,
			len:          3,
			isPartNumber: true,
			symbols: []symbol{
				{value: "*", row: 0, col: 2},
			},
		},
		{
			prevRow:      "..........",
			currRow:      "467.......",
			nextRow:      "..........",
			start:        0,
			len:          3,
			isPartNumber: false,
			symbols:      []symbol{},
		},
		{
			prevRow:      "!.........",
			currRow:      "467.......",
			nextRow:      "..).......",
			start:        0,
			len:          3,
			isPartNumber: true,
			symbols: []symbol{
				{value: "!", row: 0, col: 0},
				{value: ")", row: 2, col: 2},
			},
		},
		{
			prevRow:      "..........",
			currRow:      "467&......",
			nextRow:      "..........",
			start:        0,
			len:          3,
			isPartNumber: true,
			symbols: []symbol{
				{value: "&", row: 1, col: 3},
			},
		},
		{
			prevRow:      "..........",
			currRow:      "$467......",
			nextRow:      "..........",
			start:        1,
			len:          3,
			isPartNumber: true,
			symbols: []symbol{
				{value: "$", row: 1, col: 0},
			},
		},
		{
			prevRow:      "..........",
			currRow:      ".467......",
			nextRow:      "....%.....",
			start:        1,
			len:          3,
			isPartNumber: true,
			symbols: []symbol{
				{value: "%", row: 2, col: 4},
			},
		},
		{
			prevRow:      "#.........",
			currRow:      ".467......",
			nextRow:      "..........",
			start:        1,
			len:          3,
			isPartNumber: true,
			symbols: []symbol{
				{value: "#", row: 0, col: 0},
			},
		},
		{
			prevRow:      "..........",
			currRow:      ".467......",
			nextRow:      "..........",
			start:        1,
			len:          3,
			isPartNumber: false,
			symbols:      []symbol{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.currRow, func(t *testing.T) {
			s := span{
				start: tt.start,
				len:   tt.len,
			}

			symbols, ok := s.isPartNumber(
				strings.Split(tt.prevRow, ""),
				strings.Split(tt.nextRow, ""),
				strings.Split(tt.currRow, ""),
				1,
			)

			assert.Equal(t, tt.isPartNumber, ok)
			assert.Equal(t, tt.symbols, symbols)
		})
	}
}
