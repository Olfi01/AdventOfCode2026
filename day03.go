package main

import (
	"strconv"
	"strings"
)

type Day03 struct{}

func ReadMap(input string) [][]bool {
	grid := [][]bool{}
	for sRow := range strings.SplitSeq(input, "\n") {
		if strings.TrimSpace(sRow) == "" {
			continue
		}
		row := []bool{}
		for char := range strings.SplitSeq(sRow, "") {
			if strings.TrimSpace(char) == "" {
				continue
			}
			if char == "#" {
				row = append(row, true)
			} else {
				row = append(row, false)
			}
		}
		grid = append(grid, row)
	}
	return grid
}

func (Day03) Part1(input string) (string, error) {
	grid := ReadMap(input)
	squares := 0
	for row := range len(grid) {
		for col := range len(grid[row]) {
			if !grid[row][col] {
				continue
			}
			for length := 1; length < (len(grid[row])-col) && length < (len(grid)-row); length++ {
				if !grid[row][col+length] || !grid[row+length][col] || !grid[row+length][col+length] {
					continue
				}
				squares++
			}
		}
	}
	return strconv.Itoa(squares), nil
}

func HasTree(grid [][]bool, row int, col int) bool {
	if row >= len(grid) || row < 0 || col >= len(grid[row]) || col < 0 {
		return false
	}
	return grid[row][col]
}

func (Day03) Part2(input string) (string, error) {
	grid := ReadMap(input)
	squares := 0
	for row := range len(grid) {
		for col := range len(grid[row]) {
			if !grid[row][col] {
				continue
			}
			for dcol := 1; dcol < (len(grid[row]) - col); dcol++ {
				for drow := 0; drow < (len(grid) - row); drow++ {
					if HasTree(grid, row+drow, col+dcol) && HasTree(grid, row+drow+dcol, col+dcol-drow) && HasTree(grid, row+dcol, col-drow) {
						squares++
					}
				}
			}
		}
	}
	return strconv.Itoa(squares), nil
}
