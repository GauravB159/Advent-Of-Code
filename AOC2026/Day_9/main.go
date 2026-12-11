package main

import (
	"fmt"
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

func get_candidates(grid *aocutils.Grid, key aocutils.Key) []rune {
	pattern := get_pattern(grid, key)
	candidates := make(map[rune]bool)
	candidates['L'] = pattern[0] != 'N' && pattern[1] != 'N' && pattern[2] != 'Y' && pattern[3] != 'Y'
	candidates['|'] = pattern[0] != 'N' && pattern[2] != 'N' && pattern[1] != 'Y' && pattern[3] != 'Y'
	candidates['J'] = pattern[0] != 'N' && pattern[3] != 'N' && pattern[1] != 'Y' && pattern[2] != 'Y'
	candidates['F'] = pattern[1] != 'N' && pattern[2] != 'N' && pattern[0] != 'Y' && pattern[3] != 'Y'
	candidates['-'] = pattern[1] != 'N' && pattern[3] != 'N' && pattern[0] != 'Y' && pattern[2] != 'Y'
	candidates['7'] = pattern[2] != 'N' && pattern[3] != 'N' && pattern[0] != 'Y' && pattern[1] != 'Y'
	candidate_values := make([]rune, 0)
	for key, val := range candidates {
		if val {
			candidate_values = append(candidate_values, key)
		}
	}
	return candidate_values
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

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	changed_count := 1
	for changed_count != 0 {
		changed_count = 0
		for key, value := range grid.Data {
			if value != '.' {
				continue
			}
			candidates := get_candidates(&grid, key)
			if len(candidates) == 1 {
				new_char := candidates[0]
				changed_count += 1
				grid.SetValue(key.Row, key.Col, int(new_char))
			}
		}
	}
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

func check_looped_and_find_next(grid *aocutils.Grid, node aocutils.Key, visited *map[aocutils.Key]bool, prev aocutils.Key) (bool, aocutils.Key) {
	if (*visited)[node] {
		return true, node
	}
	if grid.Data[node] == '.' {
		return false, node
	}
	(*visited)[node] = true
	directions := get_directions(rune(grid.Data[node]))
	for _, direction := range directions {
		next_node := aocutils.Key{Row: node.Row + direction.Row, Col: node.Col + direction.Col}
		if next_node.Col == prev.Col && next_node.Row == prev.Row {
			continue
		}
		looped, new_node := check_looped_and_find_next(grid, next_node, visited, node)
		if !looped {
			return looped, new_node
		}
	}
	return true, node
}

// New idea: Try to compress the grid since it's too large to keep traversing. We only need to know what a potential candidate connects the current one to, not all the points in between.
// So pre-compute a list of that and use that as a graph. Instead of 140 * 140, it becomes a graph with ~1800 nodes and 3 edges which is doable.
func fill_grid(grid *aocutils.Grid, key aocutils.Key, level int, target int) bool {
	candidates := get_candidates(grid, key)
	for _, candidate := range candidates {
		grid.Data[key] = int(candidate)
		if !check_coord_invalid(grid, key) {
			looped, next_key := check_looped_and_find_next(grid, key, &map[aocutils.Key]bool{}, key)
			if looped && level == target-1 {
				return true
			}
			if !looped {
				found := fill_grid(grid, next_key, level+1, target)
				if found {
					return true
				}
			}
		}
		grid.Data[key] = int('.')
	}
	return false
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	changed_count := 1
	target := 0
	var start aocutils.Key
	for changed_count != 0 {
		changed_count = 0
		target = 0
		for key, value := range grid.Data {
			if value != '.' {
				continue
			}
			target += 1
			start = key
			candidates := get_candidates(&grid, key)
			if len(candidates) == 1 {
				new_char := candidates[0]
				changed_count += 1
				grid.SetValue(key.Row, key.Col, int(new_char))
			}
		}
	}
	grid.PrintChar()
	fill_grid(&grid, start, 0, target)
	fmt.Println()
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
