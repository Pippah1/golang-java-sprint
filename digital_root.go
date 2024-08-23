package sprint

func DigitalRoot(n int) int {

	if n < 0 {
		return 0
	}

	return recSum(n)
}

func recSum(n int) int {
	if n < 10 {
		return n
	}
	sum := 0

	for n > 0 {
		sum += n % 10
		n /= 10
	}

	return recSum(sum)
}
