package sprint

func ToUpperCase(s string) string {

	var result string = ""

	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			result += string('A' + (char - 'a'))

		} else {
			result += string(char)
		}
	}
	return result
}
