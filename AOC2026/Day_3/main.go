package main

import (
	"fmt"
	"strconv"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	trees := make(map[aocutils.Key]bool)
	for key, value := range grid.Data {
		if value == '#' {
			trees[key] = true
		}
	}
	square_count := 0
	for key := range trees {
		for candidate := range trees {
			if key == candidate {
				continue
			}
			check_x := candidate.Col - key.Col
			check_y := candidate.Row - key.Row
			if check_x <= 0 || check_y <= 0 {
				continue
			}
			if check_x != check_y {
				continue
			}
			bottom_left := aocutils.Key{Row: key.Row + check_x, Col: key.Col}
			top_right := aocutils.Key{Row: key.Row, Col: key.Col + check_y}
			if _, exists := trees[bottom_left]; !exists {
				continue
			}
			if _, exists := trees[top_right]; !exists {
				continue
			}
			square_count += 1
		}
	}
	return strconv.Itoa(square_count)
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	trees := make(map[aocutils.Key]bool)
	for key, value := range grid.Data {
		if value == '#' {
			trees[key] = true
		}
	}
	square_count := 0
	for key := range trees {
		for candidate := range trees {
			if key == candidate {
				continue
			}
			check_x := candidate.Col - key.Col
			check_y := candidate.Row - key.Row
			if check_x < 0 || check_y <= 0 {
				continue
			}
			bottom_right := aocutils.Key{Row: candidate.Row + check_x, Col: candidate.Col - check_y}
			bottom_left := aocutils.Key{Row: bottom_right.Row - check_y, Col: bottom_right.Col - check_x}
			if _, exists := trees[bottom_right]; !exists {
				continue
			}
			if _, exists := trees[bottom_left]; !exists {
				continue
			}
			square_count += 1
		}
	}
	return strconv.Itoa(square_count)
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
