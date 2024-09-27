package sprint

import "strings"

func ConvertAnyToDec(s string, base string) int {
	// validate base
	if !isValidBase2(base) {
		return 0
	}

	var result int = 0
	var baseLen int = len(base)

	for _, char := range s {
		// Find the index of char in the base
		index := strings.IndexRune(base, char)
		if index == -1 {
			// If the character is not found in base, the string is invalid
			return 0
		}

		// Accumulate the result by converting the character to its decimal equivalent
		result = result*baseLen + index
	}

	return result

}

// Helper function to validate the base
func isValidBase2(base string) bool {
	if len(base) < 2 {
		return false
	}

	// map for base characters
	var charMap map[rune]bool = make(map[rune]bool)

	// go through base chars one by one and add them to charMap
	// check if the base chars are unique in base
	for _, char := range base {
		if char == '+' || char == '-' || charMap[char] {
			return false
		}
		charMap[char] = true
	}

	return true
}
