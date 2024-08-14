package sprint

func NbrBase(n int, base string) string {
	if !isValidBase(base) {
		return "NV"
	}

	if n == 0 {
		return string(base[0])
	}

	var negative bool = n < 0
	if negative {
		n = -n
	}

	var result string = ""
	var baseLen int = len(base)

	for n > 0 {
		remainder := n % baseLen
		result = string(base[remainder]) + result
		n = n / baseLen
	}

	if negative {
		result = "-" + result
	}

	return result
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	var charMap map[rune]bool = make(map[rune]bool)

	for _, char := range base {
		if char == '+' || char == '-' || charMap[char] {
			return false
		}
		charMap[char] = true
	}

	return true
}
