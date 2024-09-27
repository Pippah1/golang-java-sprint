package sprint

func SplitWhitespaces(s string) []string {
	var result []string = make([]string, 0)
	var temp string

	for _, char := range s {
		// If char is a whitespace, append temp to result if it's not empty
		if char == ' ' || char == '\n' || char == '\t' || char == '\r' || char == '\v' {
			if temp != "" {
				result = append(result, temp)
				temp = ""
			}
		} else {
			temp += string(char)
		}
	}

	// add the last word if temp is not empty
	if temp != "" {
		result = append(result, temp)
	}

	return result
}
