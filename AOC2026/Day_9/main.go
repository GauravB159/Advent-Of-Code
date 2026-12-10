package main

import (
	"fmt"
	"strconv"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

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
			pattern := ""
			var up, down, left, right int
			var exists bool
			var new_char rune = ' '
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
			if (pattern[0] == 'N' && pattern[1] == 'N') || (pattern[2] == 'Y' && pattern[3] == 'Y') {
				new_char = '7'
			} else if (pattern[1] == 'N' && pattern[2] == 'N') || (pattern[3] == 'Y' && pattern[0] == 'Y') {
				new_char = 'J'
			} else if (pattern[2] == 'N' && pattern[3] == 'N') || (pattern[0] == 'Y' && pattern[1] == 'Y') {
				new_char = 'L'
			} else if (pattern[3] == 'N' && pattern[0] == 'N') || (pattern[1] == 'Y' && pattern[2] == 'Y') {
				new_char = 'F'
			} else if (pattern[0] == 'N' && pattern[2] == 'N') || (pattern[1] == 'Y' && pattern[3] == 'Y') {
				new_char = '-'
			} else if (pattern[1] == 'N' && pattern[3] == 'N') || (pattern[0] == 'Y' && pattern[2] == 'Y') {
				new_char = '|'
			}
			if new_char != ' ' {
				changed_count += 1
				grid.SetValue(key.Row, key.Col, int(new_char))
			}
		}
	}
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
	return strconv.Itoa(sum)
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
