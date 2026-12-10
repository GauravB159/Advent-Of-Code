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

type Node struct {
	key       aocutils.Key
	value     rune
	neighbors string
}

// Current solution doesn't work because loops seem to be formed. Next to try: start at a fixed point and start filling empty slots reachable by greedy searhc
// At the first '.' call the function recursively, for others just follow the path. This will help with loop detection as well, if a loop is detected, fail the function
func fill_grid(grid *aocutils.Grid, key aocutils.Key, to_visit *map[aocutils.Key]bool, visited *map[Node]bool) bool {
	if len(*to_visit) == 0 {
		fmt.Println("Done")
		return true
	}
	if !(*to_visit)[key] {
		return false
	}
	fmt.Println(key)
	grid.PrintChar()
	neighbors := ""
	if up, exists := grid.GetPrevRow(&key); exists {
		neighbors += string(up)
	} else {
		neighbors += "#"
	}
	if right, exists := grid.GetNextCol(&key); exists {
		neighbors += string(right)
	} else {
		neighbors += "#"
	}
	if down, exists := grid.GetNextRow(&key); exists {
		neighbors += string(down)
	} else {
		neighbors += "#"
	}
	if left, exists := grid.GetPrevCol(&key); exists {
		neighbors += string(left)
	} else {
		neighbors += "#"
	}
	candidates := get_candidates(grid, key)

	for _, candidate := range candidates {
		if (*visited)[Node{
			key:       key,
			value:     candidate,
			neighbors: neighbors,
		}] {
			continue
		}
		(*visited)[Node{
			key:       key,
			value:     candidate,
			neighbors: neighbors,
		}] = true
		grid.Data[key] = int(candidate)
		if !check_coord_invalid(grid, key) {
			delete(*to_visit, key)
			for k := range *to_visit {
				found := fill_grid(grid, k, to_visit, visited)
				if found {
					return true
				}
				break
			}
			(*to_visit)[key] = true
		}
		grid.Data[key] = int('.')
	}
	return false
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	grid := aocutils.CreateCharacterGrid(lines)
	changed_count := 1
	to_visit := make(map[aocutils.Key]bool)
	for changed_count != 0 {
		changed_count = 0
		to_visit = make(map[aocutils.Key]bool)
		for key, value := range grid.Data {
			if value != '.' {
				continue
			}
			to_visit[key] = true
			candidates := get_candidates(&grid, key)
			if len(candidates) == 1 {
				new_char := candidates[0]
				changed_count += 1
				grid.SetValue(key.Row, key.Col, int(new_char))
			}
		}
	}
	visited := make(map[Node]bool)
	for k := range to_visit {
		fill_grid(&grid, k, &to_visit, &visited)
		break
	}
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
