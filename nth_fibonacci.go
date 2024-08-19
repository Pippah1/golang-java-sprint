package sprint

func NthFibonacci(index int) int {
	if index < 0 {
		return -1
	}

	// Base case: The first Fibonacci number
	if index == 0 {
		return 0
	}

	// Base case: The second Fibonacci number
	if index == 1 {
		return 1
	}

	// Recursive case: F(n) = F(n-1) + F(n-2)
	return NthFibonacci(index-1) + NthFibonacci(index-2)
}
