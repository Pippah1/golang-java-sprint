package sprint

func StrReverse(s string) string {
	var result string = ""

	for _, char := range s {
		result = string(char) + result
	}

	return result
}
