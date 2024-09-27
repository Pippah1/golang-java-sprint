package sprint

func ToThePowerRecursive(n int, power int) int {
	// Handle negative powers by returning 0
	if power < 0 {
		return 0
	}

	// Base case: if power is 0, return 1 (since n^0 = 1)
	if power == 0 {
		return 1
	}

	// Recursive case: multiply n by the result of n^(power-1)
	return n * ToThePowerRecursive(n, power-1)
}
