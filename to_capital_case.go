package sprint

func ToCapitalCase(s string) string {
	var result string = ""

	for i, char := range s {
		if i == 0 ||
			!(((s[i-1]) >= 'a' && s[i-1] <= 'z') ||
				(s[i-1] >= 'A' && s[i-1] <= 'Z') ||
				(s[i-1] >= '0' && s[i-1] <= '9')) {
			if char >= 'a' && char <= 'z' {
				result += string('A' + (char - 'a'))
			} else {
				result += string(char)
			}
		} else if char >= 'A' && char <= 'Z' {
			result += string('a' + (char - 'A'))
		} else {
			result += string(char)
		}
	}

	return result
}
