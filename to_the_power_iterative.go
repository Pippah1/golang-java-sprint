package sprint

func ToThePowerIterative(n int, power int) int {

	if power < 0 {
		return 0
	}

	var result int = 1

	for i := 1; i <= power; i++ {
		result = result * n
	}

	if result > 9223372036854775807 {
		result = 0
	}

	return result
}
