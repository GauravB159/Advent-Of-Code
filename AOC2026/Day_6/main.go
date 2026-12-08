package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

type Node struct {
	label    string
	distance int
}

func run_bfs(start string, graph map[string][]string) int {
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
		for _, second_node := range graph[node.label] {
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
		max_dist := run_bfs(node, graph)
		if max_dist <= min_max_dist {
			min_max_dist = max_dist
			min_max_node = node
		}
	}
	return min_max_node
}

// func twostar(filename string) string {
// 	lines := aocutils.Readfile(filename)
// 	result := ""
// 	for _, line := range lines {
// 		fmt.Println(line)
// 	}
// 	return result
// }

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	// aocutils.Timer("2 star", twostar, "input.txt")
}
