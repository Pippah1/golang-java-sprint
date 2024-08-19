package sprint

func FactorialIterative(n int) int {
	// int
	// fmt.Printf("int min - max: %d - %d\n", math.MinInt, math.MaxInt)

	if n < 0 {
		return 0
	}

	if n > 9223372036854775807 {
		return 0
	}

	var result int = 1

	for i := 2; i <= n; i++ {
		result *= i
	}

	return result
}
