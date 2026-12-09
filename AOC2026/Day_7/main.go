package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
	"gonum.org/v1/gonum/mat"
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

func create_equation_map(operations []Node, grid *map[string]aocutils.Key, variables *map[string]float64) ([]float64, []float64, []float64) {
	lhs := make([]float64, 0)
	rhs_x := make([]float64, 0)
	rhs_y := make([]float64, 0)
	for idx, node := range operations {
		inner_lhs := make([]float64, len(*variables))
		switch node.operation {
		case From:
			label_idx := int((*variables)[node.label])
			reference_idx := int((*variables)[node.reference_one])
			inner_lhs[label_idx] = 1
			inner_lhs[reference_idx] = -1
			rhs_x = append(rhs_x, float64(node.x))
			rhs_y = append(rhs_y, float64(node.y))
			if value, exists := (*grid)[node.label]; exists {
				inner_lhs[label_idx] = 0
				rhs_x[idx] = float64(rhs_x[idx]) - float64(value.Row)
				rhs_y[idx] = float64(rhs_x[idx]) - float64(value.Col)
			} else if value, exists := (*grid)[node.reference_one]; exists {
				inner_lhs[reference_idx] = 0
				rhs_x[idx] = float64(rhs_x[idx]) + float64(value.Row)
				rhs_y[idx] = float64(rhs_x[idx]) + float64(value.Col)
			}
		case Between:
			label_idx := int((*variables)[node.label])
			reference_one_idx := int((*variables)[node.reference_one])
			reference_two_idx := int((*variables)[node.reference_two])
			inner_lhs[label_idx] = 2
			inner_lhs[reference_one_idx] = -1
			inner_lhs[reference_two_idx] = -1
			rhs_x = append(rhs_x, 0)
			rhs_y = append(rhs_y, 0)
			if value, exists := (*grid)[node.label]; exists {
				inner_lhs[label_idx] = 0
				rhs_x[idx] = -2 * float64(value.Row)
				rhs_y[idx] = -2 * float64(value.Col)
			} else if value, exists := (*grid)[node.reference_one]; exists {
				inner_lhs[reference_one_idx] = 0
				rhs_x[idx] = float64(value.Row)
				rhs_y[idx] = float64(value.Col)
			} else if value, exists := (*grid)[node.reference_two]; exists {
				inner_lhs[reference_two_idx] = 0
				rhs_x[idx] = float64(value.Row)
				rhs_y[idx] = float64(value.Col)
			}
		}
		lhs = append(lhs, inner_lhs...)
	}
	return lhs, rhs_x, rhs_y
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
	variables := make(map[string]float64)
	count := 0.0
	for _, operation := range operations {
		if _, exists := variables[operation.label]; !exists && operation.label != "" {
			variables[operation.label] = count
			count += 1
		}
		if _, exists := variables[operation.reference_one]; !exists && operation.reference_one != "" {
			variables[operation.reference_one] = count
			count += 1
		}
		if _, exists := variables[operation.reference_two]; !exists && operation.reference_two != "" {
			variables[operation.reference_two] = count
			count += 1
		}
	}
	lhs, rhs_x, rhs_y := create_equation_map(operations, &grid, &variables)
	a := mat.NewDense(len(rhs_x), len(lhs)/len(rhs_x), lhs)
	b := mat.NewDense(len(rhs_x), 1, rhs_x)
	c := mat.NewDense(len(rhs_y), 1, rhs_y)
	var x mat.Dense
	x.Solve(a, b)
	var y mat.Dense
	y.Solve(a, c)
	result_idx := int(variables["X"])
	result_x := int(math.Round(x.At(result_idx, 0)))
	result_y := int(math.Round(y.At(result_idx, 0)))
	result = fmt.Sprintf("%d,%d", result_x, result_y)
	return result
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
