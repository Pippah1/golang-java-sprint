package sprint

func Countdown(n int) string {
result := ""
	for i := n; i >= 0; i -= 2 {

		if len(result) > 0 {
			result += ", "
		}

	}
	result += "!"
	return result
}