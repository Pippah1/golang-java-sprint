package sprint

func BetweenLimits(from, to rune) string {
	if from == to {
		return " "
	}
	start := from
	end := to
	if from > to {
		start = to
		end = from
	}
	result := ""

	for r := start + 1; r < end; r++ {
		result += string(r)
	}
	return result
}