package sprint

import "strings"

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {

	// Step 1: Convert the number from baseFrom to decimal
	decimalValue := ConvertAnyToDec2(nbr, baseFrom)

	// Handle invalid cases (0 is valid for the base)
	if decimalValue == 0 && nbr != string(baseFrom[0]) {
		return "0"
	}

	//Step 2: Convert the decimal value to baseTo
	return ConvertDecToAny(decimalValue, baseTo)
}

func ConvertAnyToDec2(s string, base string) int {
	// validate base
	if !isValidBase3(base) {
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

// ConvertDecToAny converts a decimal number to a specified base
func ConvertDecToAny(n int, base string) string {
	if !isValidBase3(base) {
		return "NV" // Not Valid
	}

	baseLen := len(base)
	if n == 0 {
		return string(base[0])
	}

	result := ""
	for n > 0 {
		result = string(base[n%baseLen]) + result
		n /= baseLen
	}

	return result
}

// Helper function to validate the base
func isValidBase3(base string) bool {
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
