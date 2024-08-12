package sprint

// Accumulate calculates the sum of all numbers from 1 up to n.
// If n is less than or equal to 0, the function returns 0.
// Otherwise, it adds all numbers from 1 to n and returns the total sum.
func Accumulate(n int) int {
	// If n is 0 or negative, return 0 because there's no positive range to sum
	if n <= 0 {
		return 0
	}

	// Initialize a variable to keep track of the sum
	sum := 0

	// Loop from 1 to n, adding each number to sum
	for i := 1; i <= n; i++ {
		sum += i
	}

	// Return the total sum of numbers from 1 to n
	return sum
}
