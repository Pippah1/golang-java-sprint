package sprint

func Accumulate(n int) int {
for  n > 0 {
	Accumulate(n)
	return n
} if n < 0 {
		return 0
}
}