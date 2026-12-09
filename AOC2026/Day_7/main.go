package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

type Node struct {
	x             int
	y             int
	reference_one string
	reference_two string
	label         string
	operation     Operation
}

type Operation int

const (
	From Operation = iota
	Between
)

func onestar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	grid := make(map[string]aocutils.Key)
	operations := make([]Node, 0)

	for _, line := range lines {
		if strings.Contains(line, "is at") {
			init_coords := strings.Split(line, " is at ")
			coords := strings.Split(init_coords[1], ",")
			row, _ := strconv.Atoi(coords[0])
			col, _ := strconv.Atoi(coords[1])
			grid[init_coords[0]] = aocutils.Key{
				Row: row,
				Col: col,
			}
		} else if strings.Contains(line, "from") {
			init_split := strings.Split(line, " from ")
			final_split := strings.Split(init_split[0], " is ")
			coords := strings.Split(final_split[1], ",")
			row, _ := strconv.Atoi(coords[0])
			col, _ := strconv.Atoi(coords[1])
			reference := init_split[1]
			operations = append(operations, Node{
				x:             row,
				y:             col,
				reference_one: reference,
				label:         final_split[0],
				operation:     From,
			})
		} else if strings.Contains(line, "is between") {
			init_split := strings.Split(line, " is between ")
			final_split := strings.Split(init_split[1], " and ")
			operations = append(operations, Node{
				reference_one: final_split[0],
				reference_two: final_split[1],
				label:         init_split[0],
				operation:     Between,
			})
		}
	}
	for len(operations) != 0 {
		new_operations := make([]Node, 0)
		for _, operation := range operations {
			if operation.operation == From {
				if coord, exists := grid[operation.reference_one]; exists {
					grid[operation.label] = aocutils.Key{
						Row: coord.Row + operation.x,
						Col: coord.Col + operation.y,
					}
					continue
				}
			} else if operation.operation == Between {
				if coord_one, exists_one := grid[operation.reference_one]; exists_one {
					if coord_two, exists_two := grid[operation.reference_two]; exists_two {
						grid[operation.label] = aocutils.Key{
							Row: (coord_one.Row + coord_two.Row) / 2,
							Col: (coord_one.Col + coord_two.Col) / 2,
						}
						continue
					}
				}
			}
			new_operations = append(new_operations, operation)
		}
		if len(new_operations) != len(operations) {
			operations = new_operations
		} else {
			operations = []Node{}
		}
	}
	result = fmt.Sprintf("%d,%d", grid["SHOVEL"].Row, grid["SHOVEL"].Col)
	return result
}

type Term struct {
	coefficient_x float64
	coefficient_y float64
	variable      string
}

type Equation []Term

func create_equation_map(operations []Node) map[string][]Equation {
	mapping := make(map[string][]Equation)
	for _, node := range operations {
		switch node.operation {
		case From:
			if _, exists := mapping[node.label]; !exists {
				mapping[node.label] = make([]Equation, 0)
			}
			equation_one := Equation{
				Term{coefficient_x: 1, coefficient_y: 1, variable: node.reference_one},
				Term{coefficient_x: float64(node.x), coefficient_y: float64(node.y), variable: ""},
			}
			mapping[node.label] = append(mapping[node.label], equation_one)

			if _, exists := mapping[node.reference_one]; !exists {
				mapping[node.reference_one] = make([]Equation, 0)
			}
			equation_two := Equation{
				Term{coefficient_x: 1, coefficient_y: 1, variable: node.label},
				Term{coefficient_x: -1 * float64(node.x), coefficient_y: -1 * float64(node.y), variable: ""},
			}
			mapping[node.reference_one] = append(mapping[node.reference_one], equation_two)
		case Between:
			if _, exists := mapping[node.label]; !exists {
				mapping[node.label] = make([]Equation, 0)
			}
			equation_one := Equation{
				Term{coefficient_x: 0.5, coefficient_y: 0.5, variable: node.reference_one},
				Term{coefficient_x: 0.5, coefficient_y: 0.5, variable: node.reference_two},
			}
			mapping[node.label] = append(mapping[node.label], equation_one)
			if _, exists := mapping[node.reference_one]; !exists {
				mapping[node.reference_one] = make([]Equation, 0)
			}
			equation_two := Equation{
				Term{coefficient_x: 2, coefficient_y: 2, variable: node.label},
				Term{coefficient_x: -0.5, coefficient_y: -0.5, variable: node.reference_two},
			}
			mapping[node.reference_one] = append(mapping[node.reference_one], equation_two)
			if _, exists := mapping[node.reference_two]; !exists {
				mapping[node.reference_two] = make([]Equation, 0)
			}
			equation_three := Equation{
				Term{coefficient_x: 2, coefficient_y: 2, variable: node.label},
				Term{coefficient_x: -0.5, coefficient_y: -0.5, variable: node.reference_one},
			}
			mapping[node.reference_two] = append(mapping[node.reference_two], equation_three)
		}
	}
	return mapping
}

func expand_recursively(equation *Equation, mapping *map[string][]Equation, visited *map[string]bool, grid *map[string]aocutils.Key, level int, grid_matches *map[string]bool) bool {
	if level > 150 {
		return false
	}
	for idx := 0; idx < len(*equation); idx++ {
		eq := (*equation)[idx]
		if (*visited)[eq.variable] {
			return false
		}
		if _, exists := (*grid)[eq.variable]; exists {
			(*grid_matches)[eq.variable] = true
			continue
		}
		if eq.variable != "" {
			(*visited)[eq.variable] = true
			options := (*mapping)[eq.variable]
			for _, option := range options {
				use := true
				for _, term := range option {
					if term.variable != "" && (*visited)[term.variable] {
						use = false
					}
				}
				if !use {
					continue
				}
				new_equation := slices.Delete(slices.Clone(*equation), idx, idx+1)
				for _, t := range option {
					new_equation = append(new_equation, Term{
						variable:      t.variable,
						coefficient_x: t.coefficient_x * eq.coefficient_x,
						coefficient_y: t.coefficient_y * eq.coefficient_y,
					})
				}
				// fmt.Println(new_equation, level)
				found := expand_recursively(&new_equation, mapping, visited, grid, level+1, grid_matches)
				// fmt.Println()
				if found {
					return true
				}
			}
			(*visited)[eq.variable] = false
		}
	}
	fmt.Println(equation)
	return true
	// fmt.Println()
}

func twostar(filename string) string {
	lines := aocutils.Readfile(filename)
	result := ""
	grid := make(map[string]aocutils.Key)
	operations := make([]Node, 0)

	for _, line := range lines {
		if strings.Contains(line, "is at") {
			init_coords := strings.Split(line, " is at ")
			coords := strings.Split(init_coords[1], ",")
			row, _ := strconv.Atoi(coords[0])
			col, _ := strconv.Atoi(coords[1])
			grid[init_coords[0]] = aocutils.Key{
				Row: row,
				Col: col,
			}
		} else if strings.Contains(line, "from") {
			init_split := strings.Split(line, " from ")
			final_split := strings.Split(init_split[0], " is ")
			coords := strings.Split(final_split[1], ",")
			row, _ := strconv.Atoi(coords[0])
			col, _ := strconv.Atoi(coords[1])
			reference := init_split[1]
			operations = append(operations, Node{
				x:             row,
				y:             col,
				reference_one: reference,
				label:         final_split[0],
				operation:     From,
			})
		} else if strings.Contains(line, "is between") {
			init_split := strings.Split(line, " is between ")
			final_split := strings.Split(init_split[1], " and ")
			operations = append(operations, Node{
				reference_one: final_split[0],
				reference_two: final_split[1],
				label:         init_split[0],
				operation:     Between,
			})
		}
	}
	for true {
		new_operations := make([]Node, 0)
		for _, operation := range operations {
			if operation.operation == From {
				if coord, exists := grid[operation.reference_one]; exists {
					grid[operation.label] = aocutils.Key{
						Row: coord.Row + operation.x,
						Col: coord.Col + operation.y,
					}
					continue
				}
				if coord, exists := grid[operation.label]; exists {
					grid[operation.reference_one] = aocutils.Key{
						Row: coord.Row - operation.x,
						Col: coord.Col - operation.y,
					}
					continue
				}
			} else if operation.operation == Between {
				if coord_one, exists_one := grid[operation.reference_one]; exists_one {
					if coord_two, exists_two := grid[operation.reference_two]; exists_two {
						grid[operation.label] = aocutils.Key{
							Row: (coord_one.Row + coord_two.Row) / 2,
							Col: (coord_one.Col + coord_two.Col) / 2,
						}
						continue
					}
				}
				if coord_one, exists_one := grid[operation.reference_one]; exists_one {
					if coord_label, exists_label := grid[operation.label]; exists_label {
						grid[operation.reference_two] = aocutils.Key{
							Row: 2*coord_label.Row - coord_one.Row,
							Col: 2*coord_label.Col - coord_one.Col,
						}
						continue
					}
				}
				if coord_two, exists_two := grid[operation.reference_two]; exists_two {
					if coord_label, exists_label := grid[operation.label]; exists_label {
						grid[operation.reference_one] = aocutils.Key{
							Row: 2*coord_label.Row - coord_two.Row,
							Col: 2*coord_label.Col - coord_two.Col,
						}
						continue
					}
				}
			}
			new_operations = append(new_operations, operation)
		}
		if len(new_operations) != len(operations) {
			operations = new_operations
		} else {
			break
		}
	}
	mapping := create_equation_map(operations)
	equation := slices.Clone(mapping["X"][0])
	visited := make(map[string]bool)
	grid_matches := make(map[string]bool)
	visited["X"] = true
	expand_recursively(&equation, &mapping, &visited, &grid, 0, &grid_matches)
	fmt.Println(grid_matches)
	return result
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
