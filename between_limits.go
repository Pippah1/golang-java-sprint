package sprint

// BetweenLimits returns a string containing all the characters between two given characters (from and to).
// It returns an empty string if the two characters are the same.
// The characters are processed in the correct order regardless of their input order.
func BetweenLimits(from, to rune) string {
	// If the two characters are the same, return an empty string
	if from == to {
		return ""
	}

	// Determine the start and end characters for the range
	start := from
	end := to
	if from > to {
		// If from is greater than to, swap them to ensure the correct order
		start = to
		end = from
	}

	// Initialize an empty string to build the result
	result := ""

	// Loop from the character after start up to, but not including, end
	for r := start + 1; r < end; r++ {
		// Append each character to the result string
		result += string(r)
	}

	// Return the final result string
	return result
}
