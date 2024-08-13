package sprint

func StrLength(s string) []int {
	Runecount := 0
	ByteLength := 0

	for range s {
		Runecount++
	}

	ByteLength = len(s)

	return []int{Runecount, ByteLength}
}
