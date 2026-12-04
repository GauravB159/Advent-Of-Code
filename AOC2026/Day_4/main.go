package main

import (
	"fmt"
	"strconv"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func get_smallest_pattern_size(candidate []rune) int {
	for i := 1; i < len(candidate); i++ {
		min_pattern := candidate[:i]
		pointer := 0
		match := true
		for _, char := range candidate {
			if char == rune(min_pattern[pointer]) {
				pointer += 1
				pointer %= len(min_pattern)
			} else {
				match = false
				break
			}
		}
		if match {
			return len(min_pattern)
		}
	}
	return len(candidate)
}

func get_min_repeatable_string(current []rune, options []rune, idx int) int {
	if idx == len(current) {
		return get_smallest_pattern_size(current)
	}
	if current[idx] != '?' {
		return get_min_repeatable_string(current, options, idx+1)
	}
	min_best := len(current) + 1
	for _, option := range options {
		current[idx] = option
		best := get_min_repeatable_string(current, options, idx+1)
		current[idx] = '?'
		if best < min_best {
			min_best = best
		}
	}
	return min_best
}

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := 0
	for _, line := range lines {
		options := make([]rune, 0)
		keys := make(map[rune]int)
		for _, char := range line {
			if char != '?' {
				keys[char] += 1
				if keys[char] == 1 {
					options = append(options, char)
				}
			}
		}
		if len(options) == 0 {
			options = []rune{'r'}
		}
		min_count := get_min_repeatable_string([]rune(line), options, 0)
		result += min_count
	}
	return strconv.Itoa(result)
}

func get_groups(input []rune, group_size int) []map[rune]bool {
	result := make([]map[rune]bool, group_size)
	for offset := range group_size {
		result[offset] = make(map[rune]bool)
		for idx := 0; idx+offset < len(input); idx += group_size {
			if input[offset+idx] == '?' {
				continue
			}
			result[offset][input[offset+idx]] = true
		}
	}
	return result
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	input := ""
	for _, line := range lines {
		input += line
	}
	for i := 2; i <= len(input)/2; i++ {
		match := true
		for _, group := range get_groups([]rune(input), i) {
			if len(group) > 1 {
				match = false
				continue
			}
		}
		if match {
			result = strconv.Itoa(i)
			break
		}
	}
	return result
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
