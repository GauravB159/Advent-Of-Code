package main

import (
	"fmt"
	"sort"
	"strconv"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

type Item struct {
	item  int
	count int
}

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	counts := make(map[string]int)
	for _, line := range lines {
		if _, exists := counts[line]; !exists {
			counts[line] = 0
		}
		counts[line] += 1
	}
	countList := make([]Item, 0)
	for item, count := range counts {
		item, _ := strconv.Atoi(item)
		countList = append(countList, Item{
			item:  item,
			count: count,
		})
	}
	sort.SliceStable(countList, func(i, j int) bool {
		return countList[i].count > countList[j].count
	})
	resultInt := countList[0].item * countList[1].item * countList[2].item
	result = strconv.Itoa(resultInt)
	return result
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	counts := make(map[string]int)
	for _, line := range lines {
		if _, exists := counts[line]; !exists {
			counts[line] = 0
		}
		counts[line] += 1
	}
	countList := make([]Item, 0)
	for item, count := range counts {
		item, _ := strconv.Atoi(item)
		countList = append(countList, Item{
			item:  item,
			count: count,
		})
	}
	sort.SliceStable(countList, func(i, j int) bool {
		return countList[i].count < countList[j].count
	})
	resultInt := countList[0].item * countList[1].item * countList[2].item
	result = strconv.Itoa(resultInt)
	return result
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
