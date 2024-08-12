package sprint

func StrToInt(s string) int {
	result := 0
	negative := false
	i := 0

	// Check for negative sign
	if len(s) > 0 && s[0] == '-' {
		negative = true
		i = 1
	}

	for ; i < len(s); i++ {
		ch := s[i]
		// Check if the character is a digit
		if ch < '0' || ch > '9' {
			return 0
		}
		// Convert character to integer and update result
		result = result*10 + int(ch-'0')
	}

	// Apply negative sign if necessary
	if negative {
		result = -result
	}

	return result
}

// BulkAtoi converts an array of strings to an array of integers using StrToInt.
func BulkAtoi(arr []string) []int {
	result := make([]int, len(arr))

	for i, s := range arr {
		result[i] = StrToInt(s)
	}

	return result
}
