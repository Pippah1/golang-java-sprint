package sprint

func GCD(a, b int) int {
	if b != 0 {
		t := b
		b = a % b
		a = t
	}
	return a
}
