package sprint

import "fmt"

// Pairs generates all unique pairs of numbers from 00 to 99, with each pair formatted as "00 01", "00 02", etc.
// It returns these pairs as a single comma-separated string.
func Pairs() string {
	// Initialize an empty string to build the result
	result := ""

	// Loop through each number from 0 to 98 for the first number in the pair (i)
	for i := 0; i <= 98; i++ {
		// Loop through each number from i+1 to 99 for the second number in the pair (j)
		for j := i + 1; j <= 99; j++ {

			// Format the pair as "i j" with leading zeros if needed
			pair := fmt.Sprintf("%02d %02d", i, j)

			// If result already has content, add a comma and a space before adding the new pair
			if len(result) > 0 {
				result += ", "
			}

			// Append the formatted pair to the result string
			result += pair

		}
	}

	// Return the final result string with all pairs
	return result
}
