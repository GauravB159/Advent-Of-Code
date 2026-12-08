package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

type Node struct {
	label    string
	distance int
}

func run_bfs(start string, graph *map[string][]string) int {
	visited := make(map[string]bool)
	var queue aocutils.Queue[Node]
	queue.Push(Node{
		label:    start,
		distance: 0,
	})
	max_level := 0
	levels := make([]int, 0)
	for len(queue) != 0 {
		node, _ := queue.Pop()
		if visited[node.label] {
			continue
		}
		if node.distance > max_level {
			max_level = node.distance
		}
		levels = append(levels, node.distance)
		visited[node.label] = true
		for _, second_node := range (*graph)[node.label] {
			queue.Push(Node{
				label:    second_node,
				distance: node.distance + 1,
			})
		}
	}
	return max_level
}

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	graph := make(map[string][]string)
	for _, line := range lines {
		value := strings.Split(line, "-")
		node := value[0]
		edges := strings.Split(value[1], ",")
		if _, exists := graph[node]; !exists {
			graph[node] = make([]string, 0)
		}
		for _, edge := range edges {
			graph[node] = append(graph[node], edge)
			graph[edge] = append(graph[edge], node)
		}
	}

	min_max_dist := int(math.Inf(1))
	min_max_node := ""
	nodes := make([]int, 0)
	for node := range graph {
		node_int, _ := strconv.Atoi(node)
		nodes = append(nodes, node_int)
		max_dist := run_bfs(node, &graph)
		if max_dist <= min_max_dist {
			min_max_dist = max_dist
			min_max_node = node
		}
	}
	return min_max_node
}

func create_grid(start string, key aocutils.Key, graph *map[string][]string, grid *map[aocutils.Key]string, side_length int) {
	(*grid)[key] = start
	visited := make(map[string]bool)
	visited[start] = true
	for i := range side_length {
		for j := range side_length {
			if i == 0 && j == 0 {
				continue
			}
			counts := make(map[string]int)
			max_count := 0
			max_edge := ""
			if left, exists := (*grid)[aocutils.Key{Row: i - 1, Col: j}]; exists {
				for _, second_node := range (*graph)[left] {
					if visited[second_node] {
						continue
					}
					if len((*graph)[second_node]) == 4 && (i == 0 || j == 0 || i == side_length-1 || j == side_length-1) {
						continue
					}
					if len((*graph)[second_node]) == 3 && !(i == 0 || j == 0 || i == side_length-1 || j == side_length-1) {
						continue
					}
					counts[second_node] += 1
					if counts[second_node] > max_count {
						max_count = counts[second_node]
						max_edge = second_node
					}
				}
			}
			if up, exists := (*grid)[aocutils.Key{Row: i, Col: j - 1}]; exists {
				for _, second_node := range (*graph)[up] {
					if visited[second_node] {
						continue
					}
					if len((*graph)[second_node]) == 4 && (i == 0 || j == 0 || i == side_length-1 || j == side_length-1) {
						continue
					}
					if len((*graph)[second_node]) == 3 && !(i == 0 || j == 0 || i == side_length-1 || j == side_length-1) {
						continue
					}
					counts[second_node] += 1
					if counts[second_node] > max_count {
						max_count = counts[second_node]
						max_edge = second_node
					}
				}
			}
			(*grid)[aocutils.Key{Row: i, Col: j}] = max_edge
			visited[max_edge] = true
		}
	}
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	graph := make(map[string][]string)
	for _, line := range lines {
		value := strings.Split(line, "-")
		node := value[0]
		edges := strings.Split(value[1], ",")
		if _, exists := graph[node]; !exists {
			graph[node] = make([]string, 0)
		}
		for _, edge := range edges {
			graph[node] = append(graph[node], edge)
			graph[edge] = append(graph[edge], node)
		}
	}
	corners := make([]string, 0)
	for node, edges := range graph {
		if len(edges) == 2 {
			corners = append(corners, node)
		}
	}
	sort.StringSlice.Sort(corners)
	node_count := len(graph)
	side_length := int(math.Sqrt(float64(node_count)))
	targets := map[string]aocutils.Key{
		"1": {Row: 30, Col: 47},
		"2": {Row: 59, Col: 29},
		"3": {Row: 35, Col: 56},
	}
	for _, corner := range corners {
		grid := make(map[aocutils.Key]string)
		create_grid(corner, aocutils.Key{Row: 0, Col: 0}, &graph, &grid, side_length)
		row_differences := make(map[int]bool)
		col_differences := make(map[int]bool)
		for key, id := range grid {
			if id == "1" || id == "2" || id == "3" {
				row_differences[targets[id].Row-key.Row] = true
				col_differences[targets[id].Col-key.Col] = true
			}
		}
		if len(row_differences) == 1 && len(col_differences) == 1 {
			row_keys := make([]int, 0, len(row_differences))
			for k := range row_differences {
				row_keys = append(row_keys, k)
			}
			col_keys := make([]int, 0, len(col_differences))
			for k := range col_differences {
				col_keys = append(col_keys, k)
			}
			for key, id := range grid {
				if id == "2026" {
					answer := aocutils.Key{Row: key.Row + row_keys[0], Col: key.Col + col_keys[0]}
					result = fmt.Sprintf("%d,%d", answer.Col, answer.Row)
				}
			}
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
