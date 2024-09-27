package sprint

func ArrCountIf(f func(string) bool, a []string) int {
	var result int = 0
	for _, s := range a {
		if f(s) {
			result++
		}
	}

	return result

}

func IsUpper(s string) bool {
	for _, char := range s {
		if !(char >= 'A' && char <= 'Z') {
			return false
		}
	}
	return true
}

func IsAlphanumeric(s string) bool {
	for _, char := range s {
		return IsNumeric(string(char)) || IsUpper(string(char)) || IsLower(string(char))
	}
	return false
}

func IsLower(s string) bool {
	for _, char := range s {
		if !(char >= 'a' && char <= 'z') {
			return false
		}
	}
	return true
}

func IsNumeric(s string) bool {
	for _, char := range s {
		if !(char >= '0' && char <= '9') {
			return false
		}
	}
	return true
}
