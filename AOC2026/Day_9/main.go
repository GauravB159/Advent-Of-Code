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

func fill_only_candidates(grid *aocutils.Grid) (map[aocutils.Key]bool, int) {
	changed_count := 1
	all_changed := make(map[aocutils.Key]bool)
	target := 0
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
				all_changed[key] = true
				for _, new_char := range candidates {
					changed_count += 1
					grid.SetValue(key.Row, key.Col, int(new_char))
				}
			}
		}
	}
	// fmt.Println(len(all_changed))
	return all_changed, target
}

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	fill_only_candidates(&grid)
	sum := get_trace_cost(&grid)
	return strconv.Itoa(sum)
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

func check_transition_invalid(grid *aocutils.Grid, key aocutils.Key, next_key aocutils.Key) bool {
	valid_directions := get_directions(rune(grid.Data[key]))
	if grid.Data[key] == '.' {
		return false
	}
	if grid.Data[key] == '#' {
		return true
	}
	if key.Col+valid_directions[0].Col == next_key.Col && key.Row+valid_directions[0].Row == next_key.Row {
		return false
	}
	if key.Col+valid_directions[1].Col == next_key.Col && key.Row+valid_directions[1].Row == next_key.Row {
		return false
	}
	return true
}

func fill_grid(grid *aocutils.Grid, key aocutils.Key, prev aocutils.Key, level int, target int, visited *map[aocutils.Key]bool) bool {
	if level == target {
		return true
	}
	if (*visited)[key] {
		return false
	}
	value := grid.Data[key]
	if value != '.' {
		directions := get_directions(rune(value))
		var next_key aocutils.Key
		for _, direction := range directions {
			next_key = aocutils.Key{Col: key.Col + direction.Col, Row: key.Row + direction.Row}
			if next_key.Col != prev.Col || next_key.Row != prev.Row {
				break
			}
		}
		invalid_transition := check_transition_invalid(grid, key, next_key)
		if invalid_transition {
			fmt.Println("Invalid transition found", key, next_key)
			return false
		}
		(*visited)[key] = true
		result := fill_grid(grid, next_key, key, level, target, visited)
		(*visited)[key] = false
		return result
	}
	candidates := get_candidates(grid, key)
	for _, candidate := range candidates {
		grid.Data[key] = int(candidate)
		var changed map[aocutils.Key]bool
		var dot_count int
		if !check_coord_invalid(grid, key) {
			// grid.PrintChar()
			changed, dot_count = fill_only_candidates(grid)
			if dot_count < 1000 {
				fmt.Println(dot_count, level)
			}
			// grid.PrintChar()
			if dot_count == 0 {
				return true
			}
			result := fill_grid(grid, key, prev, level+1, target, visited)
			if result {
				return true
			}
		}
		for c := range changed {
			grid.Data[c] = int('.')
		}
		grid.Data[key] = int('.')
	}
	return false
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	_, target := fill_only_candidates(&grid)
	visited := make(map[aocutils.Key]bool)
	fill_grid(&grid, aocutils.Key{Row: 0, Col: 0}, aocutils.Key{Row: 0, Col: 0}, 0, target, &visited)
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
