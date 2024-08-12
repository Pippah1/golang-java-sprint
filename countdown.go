package sprint

// Countdown generates a countdown string starting from n, decrementing by 2 each time,
// and ending with "0!".
// It takes an integer n and returns a comma-separated string of numbers followed by "0!".
func Countdown(n int) string {
<<<<<<< HEAD
	// Initialize an empty string to build the result
	result := ""

	// Loop from n down to 1, decreasing by 2 each step
	for i := n; i > 0; i -= 2 {
		// If result already has content, add a comma and a space before adding the next number
		if result != "" {
			result += ", "
		}
		// Convert the integer to a string and append it to the result
		result += string('0' + rune(i))
	}

	// After the loop, if result is not empty, add a comma and a space before adding "0!"
	if result != "" {
		result += ", "
	}
	// Append "0!" to the result string
	result += "0!"

	// Return the final countdown string
=======
	result := ""

	for i := n; i > 0; i -= 2 {
		if result != "" {
			result += ", "
		}
		result += string('0' + rune(i))
	}

	if result != "" {
		result += ", "
	}
	result += "0!"

>>>>>>> refs/remotes/origin/main
	return result
}
