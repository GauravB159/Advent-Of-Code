package main

import (
	"fmt"
	"math"
	"strconv"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func get_pattern(grid *aocutils.Grid, key aocutils.Key) string {
	pattern := ""
	var up, down, left, right int
	var exists bool
	if up, exists = grid.GetPrevRow(&key); exists {
		switch up {
		case 'F', '7', '|':
			pattern += "Y"
		case '.':
			pattern += "M"
		default:
			pattern += "N"
		}
	} else {
		pattern += "N"
	}

	if right, exists = grid.GetNextCol(&key); exists {
		switch right {
		case 'J', '7', '-':
			pattern += "Y"
		case '.':
			pattern += "M"
		default:
			pattern += "N"
		}
	} else {
		pattern += "N"
	}

	if down, exists = grid.GetNextRow(&key); exists {
		switch down {
		case 'L', 'J', '|':
			pattern += "Y"
		case '.':
			pattern += "M"
		default:
			pattern += "N"
		}
	} else {
		pattern += "N"
	}

	if left, exists = grid.GetPrevCol(&key); exists {
		switch left {
		case 'L', 'F', '-':
			pattern += "Y"
		case '.':
			pattern += "M"
		default:
			pattern += "N"
		}
	} else {
		pattern += "N"
	}
	return pattern
}

func get_candidates(grid *aocutils.Grid, key aocutils.Key) map[rune]bool {
	pattern := get_pattern(grid, key)
	candidates := make(map[rune]bool)
	candidates['L'] = pattern[0] != 'N' && pattern[1] != 'N' && pattern[2] != 'Y' && pattern[3] != 'Y'
	candidates['|'] = pattern[0] != 'N' && pattern[2] != 'N' && pattern[1] != 'Y' && pattern[3] != 'Y'
	candidates['J'] = pattern[0] != 'N' && pattern[3] != 'N' && pattern[1] != 'Y' && pattern[2] != 'Y'
	candidates['F'] = pattern[1] != 'N' && pattern[2] != 'N' && pattern[0] != 'Y' && pattern[3] != 'Y'
	candidates['-'] = pattern[1] != 'N' && pattern[3] != 'N' && pattern[0] != 'Y' && pattern[2] != 'Y'
	candidates['7'] = pattern[2] != 'N' && pattern[3] != 'N' && pattern[0] != 'Y' && pattern[1] != 'Y'
	for key, val := range candidates {
		if !val {
			delete(candidates, key)
		}
	}
	return candidates
}

func get_trace_cost(grid *aocutils.Grid) int {
	print_time := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	sum := 0
	for key, value := range grid.Data {
		if value == '.' || value == '#' {
			continue
		}
		sum += (key.Col*1000 + key.Row + 1) * print_time[rune(value)]
	}
	return sum
}

func fill_only_candidates(grid *aocutils.Grid) ([]aocutils.Key, int) {
	changed_count := 1
	target := 0
	all_changed := make([]aocutils.Key, 0)
	for changed_count != 0 {
		changed_count = 0
		target = 0
		for key, value := range grid.Data {
			if value != '.' {
				continue
			}
			target += 1
			candidates := get_candidates(grid, key)
			if len(candidates) == 1 {
				all_changed = append(all_changed, key)
				for new_char := range candidates {
					changed_count += 1
					grid.SetValue(key.Row, key.Col, int(new_char))
				}
			}
		}
	}
	return all_changed, target
}

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	fill_only_candidates(&grid)
	sum := get_trace_cost(&grid)
	return strconv.Itoa(sum)
}

func check_coord_invalid(grid *aocutils.Grid, key aocutils.Key) bool {
	if value, exists := grid.GetNextCol(&key); exists && value == '.' && len(get_candidates(grid, key.NextCol())) == 0 {
		return true
	}
	if value, exists := grid.GetNextRow(&key); exists && value == '.' && len(get_candidates(grid, key.NextRow())) == 0 {
		return true
	}
	if value, exists := grid.GetPrevCol(&key); exists && value == '.' && len(get_candidates(grid, key.PrevCol())) == 0 {
		return true
	}
	if value, exists := grid.GetPrevRow(&key); exists && value == '.' && len(get_candidates(grid, key.PrevRow())) == 0 {
		return true
	}
	return false
}

func get_directions(value rune) []aocutils.Key {
	if value == '-' {
		return []aocutils.Key{{Row: 0, Col: 1}, {Row: 0, Col: -1}}
	}
	if value == '|' {
		return []aocutils.Key{{Row: 1, Col: 0}, {Row: -1, Col: 0}}
	}
	if value == 'F' {
		return []aocutils.Key{{Row: 1, Col: 0}, {Row: 0, Col: 1}}
	}
	if value == 'L' {
		return []aocutils.Key{{Row: -1, Col: 0}, {Row: 0, Col: 1}}
	}
	if value == 'J' {
		return []aocutils.Key{{Row: -1, Col: 0}, {Row: 0, Col: -1}}
	}
	if value == '7' {
		return []aocutils.Key{{Row: 1, Col: 0}, {Row: 0, Col: -1}}
	}
	return []aocutils.Key{}
}

func check_looped(grid *aocutils.Grid, node aocutils.Key, visited *map[aocutils.Key]bool, prev aocutils.Key, depth int) (bool, int) {
	if (*visited)[node] {
		return true, depth
	}
	if grid.Data[node] == '.' {
		return false, 0
	}
	(*visited)[node] = true
	directions := get_directions(rune(grid.Data[node]))
	for _, direction := range directions {
		next_node := aocutils.Key{Row: node.Row + direction.Row, Col: node.Col + direction.Col}
		if next_node.Col == prev.Col && next_node.Row == prev.Row {
			continue
		}
		looped, d := check_looped(grid, next_node, visited, node, depth+1)
		if looped {
			return looped, d
		}
	}
	return false, 0
}

func find_next_dot(grid *aocutils.Grid, node aocutils.Key, prev aocutils.Key) aocutils.Key {
	if grid.Data[node] == '.' {
		return node
	}
	directions := get_directions(rune(grid.Data[node]))
	for _, direction := range directions {
		next_node := aocutils.Key{Row: node.Row + direction.Row, Col: node.Col + direction.Col}
		if next_node.Col == prev.Col && next_node.Row == prev.Row {
			continue
		}
		new_node := find_next_dot(grid, next_node, node)
		return new_node
	}
	return node
}

func fill_grid(grid *aocutils.Grid, graph *map[Node][]Node, n Node, level int, target int, visited *map[Node]bool, min *int) bool {
	looped := false
	var changed []aocutils.Key
	var dot_count int
	node := n
	// fmt.Println(node.key, string(node.char), level)
	if grid.Data[n.key] != '.' {
		if _, exists := (*graph)[Node{
			key:  n.key,
			char: rune(grid.Data[n.key]),
		}]; !exists {
			return false
		} else {
			node = Node{
				key:  n.key,
				char: rune(grid.Data[n.key]),
			}
		}
	}
	if (*visited)[node] {
		return false
	}
	(*visited)[node] = true
	if grid.Data[n.key] == '.' {
		candidates := get_candidates(grid, node.key)
		if !candidates[node.char] {
			(*visited)[node] = false
			return false
		}
		// fmt.Println("Before filling key")
		// grid.PrintChar()
		grid.Data[node.key] = int(node.char)
		if check_coord_invalid(grid, node.key) {
			grid.Data[node.key] = '.'
			(*visited)[node] = false
			return false
		}
		// fmt.Println("Before filling only candidates")
		// grid.PrintChar()
		changed, dot_count = fill_only_candidates(grid)
		if dot_count < *min {
			fmt.Println(dot_count)
			*min = dot_count
		}
		// fmt.Println("After filling only candidates")
		// grid.PrintChar()
		for _, c := range changed {
			l, depth := check_looped(grid, c, &map[aocutils.Key]bool{}, c, 0)
			if depth == len(grid.Data)-2 {
				return true
			}
			if l {
				looped = true
				break
			}

		}
		// fmt.Println(level, node, looped, changed, dot_count)
	}
	if !looped {
		for _, next_node := range (*graph)[node] {
			found := fill_grid(grid, graph, next_node, level+1, target, visited, min)
			if found {
				return true
			}
		}
	}
	(*visited)[node] = false
	for _, c := range changed {
		grid.Data[c] = '.'
	}
	grid.Data[node.key] = '.'
	return false
}

type Node struct {
	key  aocutils.Key
	char rune
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	target := 0
	fill_only_candidates(&grid)
	graph := make(map[Node][]aocutils.Key)
	var start aocutils.Key
	for key, value := range grid.Data {
		if value != '.' {
			continue
		}
		target += 1
		candidates := get_candidates(&grid, key)
		if len(candidates) == 2 {
			start = key
		}
		for candidate := range candidates {
			edges := make([]aocutils.Key, 0)
			directions := get_directions(candidate)
			first_dot := find_next_dot(&grid, aocutils.Key{Col: key.Col + directions[0].Col, Row: key.Row + directions[0].Row}, key)
			edges = append(edges, first_dot)
			second_dot := find_next_dot(&grid, aocutils.Key{Col: key.Col + directions[1].Col, Row: key.Row + directions[1].Row}, key)
			if first_dot.Col != second_dot.Col || first_dot.Row != second_dot.Row {
				edges = append(edges, second_dot)
			}
			graph[Node{
				key:  key,
				char: candidate,
			}] = edges
		}
	}
	full_graph := make(map[Node][]Node)
	for node, edges := range graph {
		new_edges := make([]Node, 0)
		for _, second_node := range edges {
			candidates := get_candidates(&grid, second_node)
			for candidate := range candidates {
				new_edges = append(new_edges, Node{
					key:  second_node,
					char: candidate,
				})
			}
		}
		full_graph[node] = new_edges
	}
	// fmt.Println(full_graph, start)
	for candidate := range get_candidates(&grid, start) {
		visited := make(map[Node]bool)
		minimum := int(math.Inf(1))
		found := fill_grid(&grid, &full_graph, Node{key: start, char: candidate}, 0, target, &visited, &minimum)
		if found {
			break
		}
	}
	grid.PrintChar()
	sum := get_trace_cost(&grid)
	return strconv.Itoa(sum)
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
