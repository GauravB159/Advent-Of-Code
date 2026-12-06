package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	aocutils "github.com/GauravB159/aoc-go-utils"
)

func apply_operation(value int, operation string) int {
	result := ""
	if operation == "oct" {
		result = strconv.FormatInt(int64(value), 8)
	} else if operation == "bksp" {
		val := strconv.Itoa(value)
		if len(val) == 0 {
			result = "0"
		} else {
			result = val[:len(val)-1]
		}
	} else if operation[0] == '*' {
		multiplicand, _ := strconv.Atoi(operation[1:])
		result = strconv.Itoa(value * multiplicand)
	} else if operation[0] == '/' {
		dividend, _ := strconv.Atoi(operation[1:])
		result = strconv.Itoa(value / dividend)
	} else if len(strings.Split(operation, "->")) == 2 {
		val := strconv.Itoa(value)
		operands := strings.Split(operation, "->")
		result = strings.ReplaceAll(val, operands[0], operands[1])
	} else if value == 0 {
		result = operation
	} else {
		val := strconv.Itoa(value)
		result = val + operation
	}
	result_int, _ := strconv.Atoi(result)
	return result_int
}

func apply_operations(start int, operations []string) int {
	value := start
	for _, operation := range operations {
		value = apply_operation(value, operation)
	}
	return value
}

func recurse_one(operations []string, found *map[int]bool, options []string) {
	if len(operations) >= 3 {
		return
	}
	for _, option := range options {
		operations = append(operations, option)
		found_number := apply_operations(0, operations)
		(*found)[found_number] = true
		recurse_one(operations, found, options)
		operations = operations[:len(operations)-1]
	}
}

func onestar(filename string) string {
	line := aocutils.Readfile(filename)
	operations := strings.Fields(line[0])
	result := 0
	operations = aocutils.Map(operations, func(a string) string {
		return a[1 : len(a)-1]
	})
	found := make(map[int]bool)
	recurse_one([]string{}, &found, operations)
	for key := range found {
		result += key
	}
	return strconv.Itoa(result)
}

func get_replacement_options(base []rune, original rune, replacement rune, candidates map[string]bool) {
	if candidates[string(base)] {
		return
	}
	for i, char := range base {
		if char == original {
			base[i] = replacement
			get_replacement_options(base, original, replacement, candidates)
			base[i] = original
		}
	}
	candidates[string(base)] = true
}

func apply_operation_inverse(value int, operation string) []int {
	result := []int{}
	if operation == "oct" {
		val := strconv.Itoa(value)
		res, err := strconv.ParseInt(val, 8, 32)
		if err == nil {
			result = append(result, int(res))
		} else {
			result = append(result, value)
		}
	} else if operation == "bksp" {
		val := strconv.Itoa(value)
		if len(val) >= 4 {
			return append(result, value)
		}
		for i := range 10 {
			value := val + strconv.Itoa(i)
			res, _ := strconv.Atoi(value)
			result = append(result, res)
		}
	} else if operation[0] == '*' {
		multiplicand, _ := strconv.Atoi(operation[1:])
		if value/multiplicand == 0 {
			result = append(result, value)
		} else if value%multiplicand == 0 {
			result = append(result, value/multiplicand)
		} else {
			result = append(result, value)
		}
	} else if operation[0] == '/' {
		dividend, _ := strconv.Atoi(operation[1:])
		new_val := value * dividend
		if new_val > 9999 {
			result = append(result, value)
		} else {
			for i := range dividend {
				if new_val+i <= 9999 {
					result = append(result, new_val+i)
				}
			}
		}
	} else if len(strings.Split(operation, "->")) == 2 {
		val := strconv.Itoa(value)
		operands := strings.Split(operation, "->")
		if strings.Count(val, operands[0]) == 0 {
			options := make(map[string]bool)
			get_replacement_options([]rune(val), rune(operands[1][0]), rune(operands[0][0]), options)
			for key := range options {
				val, _ := strconv.Atoi(key)
				check := strconv.Itoa(val)
				if len(check) < len(key) {
					continue
				}
				result = append(result, val)
			}
		} else {
			result = append(result, value)
		}
	} else {
		val := strconv.Itoa(value)
		if val == operation {
			result = append(result, 0)
		} else if string(val[len(val)-1]) == operation {
			new_val, _ := strconv.Atoi(val[:len(val)-1])
			result = append(result, new_val)
		} else {
			result = append(result, value)
		}

	}
	return result
}

func has_path_to_zero(from int, operations []string, visited *map[int]bool, path []string) (bool, []string) {
	if (*visited)[from] {
		return false, path
	}
	if from == 0 {
		return true, path
	}
	(*visited)[from] = true
	for _, operation := range operations {
		val := apply_operation_inverse(from, operation)
		for _, value := range val {
			if value == from {
				continue
			}
			path = append(path, operation)
			check_has_path, final_path := has_path_to_zero(value, operations, visited, path)
			if check_has_path {
				return true, final_path
			}
			path = path[:len(path)-1]
		}
	}
	return false, path
}

func apply_operations_and_mark(start int, operations []string, visited *map[int]bool) int {
	value := start
	for _, operation := range operations {
		value = apply_operation(value, operation)
		(*visited)[value] = true
	}
	return value
}

func twostar(filename string) string {
	line := aocutils.Readfile(filename)
	operations := strings.Fields(line[0])
	result := 0
	operations = aocutils.Map(operations, func(a string) string {
		return a[1 : len(a)-1]
	})
	actual_visited := make(map[int]bool)
	for i := 9999; i >= 0; i-- {
		if actual_visited[i] {
			continue
		}
		visited := make(map[int]bool)
		_, path := has_path_to_zero(i, operations, &visited, []string{})
		slices.Reverse(path)
		apply_operations_and_mark(0, path, &actual_visited)
	}
	for key := range actual_visited {
		result += key
	}
	return strconv.Itoa(result)
}

func main() {
	aocutils.Timer("1 star", onestar, "input.txt")
	fmt.Println()
	fmt.Println()
	aocutils.Timer("2 star", twostar, "input.txt")
}
