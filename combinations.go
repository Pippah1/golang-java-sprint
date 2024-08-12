package sprint

import "fmt"

// Combinations generates all possible combinations of three distinct digits
// from 0 to 9 and returns them as a comma-separated string.
func Combinations() string {
	// Initialize an empty string to store the result
	result := ""

	// Loop through each digit for the first position (i)
	for i := 0; i <= 7; i++ {
		// Loop through each digit for the second position (j) that is greater than i
		for j := i + 1; j <= 8; j++ {
			// Loop through each digit for the third position (k) that is greater than j
			for k := j + 1; k <= 9; k++ {

				// Format the combination of digits (i, j, k) into a string
				triplet := fmt.Sprintf("%d%d%d", i, j, k)

				// If result already has some content, add a comma and a space before adding the new combination
				if len(result) > 0 {
					result += ", "
				}

				// Append the new combination to the result string
				result += triplet

			}
		}
	}

	// Return the final result string with all combinations
	return result
}
