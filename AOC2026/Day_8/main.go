package main

import (
	"fmt"
	"math"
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
			fmt.Println(substr, data[start-1:start+length-1])
			break
		}
	}

	return data[start-1 : start+length-1]
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	seed := strings.Split(lines[0], ": ")[1]
	data := seed
	start = start + 100000000000000
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])
	iteration := 0
	result := ""
	count := 0
	max_length := 2*int(math.Sqrt(float64(2*start+length+1))) + 1
	for true {
		if len(data) <= max_length {
			substr := ""
			for i := iteration; i < 2*iteration+1; i++ {
				substr = string(data[i]) + substr
			}
			data += substr
		}
		iteration += 1
		count += iteration
		if count > start+length {
			final_str_start := count - iteration
			offset := start - length - final_str_start
			for i := 2*iteration - offset - length/2 - 1; i >= 2*iteration-offset-3*length/2; i-- {
				result += string(data[i])
			}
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
