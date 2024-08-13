package sprint

func IsLower(s string) bool {

	for char := range s {
		if char >= 'a' && 'z' <= char {
			return true
		}
	}
	return false
}
