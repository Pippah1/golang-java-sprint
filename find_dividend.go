package sprint

// FindDividend searches for the first number in the range [from, to) that is divisible by the given divisor.
// It returns the first number that is divisible by the divisor, or -1 if no such number is found.
func FindDividend(from, to, divisor int) int {
	// Loop through each number from 'from' up to, but not including, 'to'
	for i := from; i < to; i++ {
		// Check if the current number (i) is divisible by 'divisor'
		if i%divisor == 0 {
			// If it is divisible, return this number
			return i
		}
	}
	// If no number in the range is divisible by 'divisor', return -1 to indicate that no result was found
	return -1
}
