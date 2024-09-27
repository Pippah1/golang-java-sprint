package sprint

import (
	"strconv"
	"strings"
)

func EightQueensSolver() string {
	var solutions []string
	solve([]int{}, &solutions)
	return strings.Join(solutions, "\n")
}

func solve(queens []int, solutions *[]string) {
	n := len(queens)
	if n == 8 {
		*solutions = append(*solutions, formatSolution(queens))
		return
	}

	for row := 1; row <= 8; row++ {
		if isValid(queens, row) {
			solve(append(queens, row), solutions)
		}
	}
}

func isValid(queens []int, row int) bool {
	column := len(queens) + 1
	for i, q := range queens {
		if q == row || abs(q-row) == abs((i+1)-column) {
			return false
		}
	}
	return true
}

func formatSolution(queens []int) string {
	var result strings.Builder
	for _, row := range queens {
		result.WriteString(strconv.Itoa(row))
	}
	return result.String()
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
