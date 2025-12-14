package main

import (
	"fmt"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func part_one(filename string) string {
	lines := aocutils.Readfile(filename)
	data := strings.Split(lines[0], ",")
	instructions := strings.Split(lines[2], ",")
	current := 0
	for _, instruction := range instructions {
		direction := instruction[0]
		amount, _ := strconv.Atoi(instruction[1:])
		if direction == 'R' {
			current += amount
		} else {
			current -= amount
		}
		if current < 0 {
			current = 0
		}
		if current >= len(data) {
			current = len(data) - 1
		}
	}
	return data[current]
}

func part_two(filename string) string {
	lines := aocutils.Readfile(filename)
	data := strings.Split(lines[0], ",")
	instructions := strings.Split(lines[2], ",")
	current := 0
	for _, instruction := range instructions {
		direction := instruction[0]
		amount, _ := strconv.Atoi(instruction[1:])
		if direction == 'R' {
			current += amount
		} else {
			current -= amount
		}
		if current < 0 {
			current = len(data) + current
		}
		current = current % len(data)
	}
	return data[current]
}

func part_three(filename string) string {
	lines := aocutils.Readfile(filename)
	data := strings.Split(lines[0], ",")
	instructions := strings.Split(lines[2], ",")
	current := 0
	for _, instruction := range instructions {
		direction := instruction[0]
		amount, _ := strconv.Atoi(instruction[1:])
		swap_candidate := amount % len(data)
		if direction == 'L' {
			swap_candidate = len(data) - swap_candidate
		}
		temp := data[0]
		data[0] = data[swap_candidate]
		data[swap_candidate] = temp
	}
	return data[current]
}

func main() {
	aocutils.Timer("Part 1", part_one, "input_one.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("Part 2", part_two, "input_two.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("Part 3", part_three, "input_three.txt")
}
