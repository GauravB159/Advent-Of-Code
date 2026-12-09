package main

import (
	"fmt"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	seed := strings.Split(lines[0], ": ")[1]
	data := seed
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])
	iteration := 0
	for true {
		substr := ""
		for _, char := range data[iteration : 2*iteration+1] {
			substr = string(char) + substr
		}
		iteration += 1

		data += substr
		if len(data) > start+length {
			break
		}
	}

	return data[start-1 : start+length-1]
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	start = start + 100_000_000_000_000
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])
	iteration := 0
	count := 0
	for true {
		count += iteration
		iteration += 1
		if count > start+length {
			break
		}
	}
	fmt.Println(iteration)
	return ""
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
