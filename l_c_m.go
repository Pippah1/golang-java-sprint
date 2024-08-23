package sprint

func LCM(a, b int) int {
	return a * b / GCD2(a, b)
}

func GCD2(a, b int) int {
	for b != 0 {
		t := b
		b = a % b
		a = t
	}
	return a
}
