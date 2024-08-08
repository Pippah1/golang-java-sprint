package sprint

func ReverseAlphabet(step int) string {
	if step <= 0 {
		step = 1
	}
	
	result := ""

	for i := 122; i >+ 97; i -= step {
		result += string(rune(i))
	}
	return result
}