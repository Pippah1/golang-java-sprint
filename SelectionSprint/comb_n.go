package sprint

func CombN(n int) []string {
	result := []string{}

	var generate func(current string, start int)
	generate = func(current string, start int) {
		if len(current) == n {
			result = append(result, current)
			return
		}

		for i := start; i <= 9; i++ {
			next := current + string('0'+i)
			generate(next, i+1)
		}
	}

	generate("", 0)

	return result
}
