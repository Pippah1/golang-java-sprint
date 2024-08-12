package sprint

// CountDivisible counts how many numbers in a range are divisible by a given divisor.
// It takes four integers: from (start of the range), to (end of the range), step (increment), and divisor (the number to divide by).
// It returns the count of numbers within the range that are divisible by the divisor.
func CountDivisible(from, to, step, divisor int) int {
	// If step is zero or negative, or if divisor is zero, return 0 because the input is invalid
	if step <= 0 || divisor == 0 {
		return 0
	}

	// Initialize a counter to keep track of how many numbers are divisible by divisor
	count := 0

	// Loop from 'from' to 'to' with increments of 'step'
	for i := from; i < to; i += step {
		// Check if the current number (i) is divisible by 'divisor'
		if i%divisor == 0 {
			// If it is divisible, increment the counter
			count++
		}
	}

	// Return the total count of numbers divisible by 'divisor'
	return count
}
