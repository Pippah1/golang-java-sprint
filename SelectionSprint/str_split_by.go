package sprint

func StrSplitBy(s, sep string) []string {
	var result []string = make([]string, 0)
	var temp string //accumulator for characters
	var sepLen int = len(sep)

	for i := 0; i < len(s); i++ {
		// If substr of s with length of sep is equal to sep
		// and i+sepLen is not out of bounds of length s
		if i+sepLen <= len(s) && s[i:i+sepLen] == sep {
			// Add the temp string to result
			if temp != "" {
				result = append(result, temp)
				temp = ""       //reset temp
				i += sepLen - 1 // move index after the separator
			}
		} else {
			// Accumulate characters to temp string
			temp += string(s[i])
		}
	}

	// add the last word if temp is not empty
	if temp != "" {
		result = append(result, temp)
	}

	return result
}
