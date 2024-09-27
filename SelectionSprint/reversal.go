package sprint

import (
	"strings"
)

func encrypt_reverse(s string) string {
	var result strings.Builder
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			result.WriteRune('z' - (char - 'a'))
		} else if char >= 'A' && char <= 'Z' {
			result.WriteRune('Z' - (char - 'A'))
		} else {
			result.WriteRune(char)
		}
	}
	return result.String()
}

func decrypt_reverse(s string) string {
	return encrypt_reverse(s)
}
