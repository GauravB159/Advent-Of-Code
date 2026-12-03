package main

import (
	"fmt"
	"math"
	"strconv"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	order := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	pointer := 0
	total_dist := 0
	for _, char := range lines[0] {
		dist := 1
		pointer += 1
		pointer = pointer % len(order)
		for order[pointer] != char {
			pointer += 1
			pointer = pointer % len(order)
			dist += 1
		}
		total_dist += dist
	}
	return strconv.Itoa(total_dist)
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	order := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	counts := make(map[rune]int)
	pointer := 'r'
	for _, line := range lines[0] {
		if _, exists := counts[line]; !exists {
			counts[line] = 0
		}
		counts[line] += 1
	}
	for len(counts) > 0 {
		var maxCandidate rune
		maxDistance := 0
		for candidate := range counts {
			if candidate == pointer {
				if counts[candidate] <= 0 {
					delete(counts, candidate)
				}
				maxCandidate = candidate
				break
			}
			distance := int(math.Abs(float64(order[candidate] - order[pointer])))
			if distance > maxDistance {
				maxDistance = distance
				maxCandidate = candidate
			}
		}
		result += string(maxCandidate)
		counts[maxCandidate] -= 1
		if counts[maxCandidate] <= 0 {
			delete(counts, maxCandidate)
		}
	}
	norder := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	npointer := 0
	total_dist := 0
	for _, char := range result {
		dist := 1
		npointer += 1
		npointer = npointer % len(norder)
		for norder[npointer] != char {
			npointer += 1
			npointer = npointer % len(norder)
			dist += 1
		}
		total_dist += dist
	}
	return strconv.Itoa(total_dist)
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
