package sprint

// ReverseAlphabetValue takes a lowercase letter (ch) and returns the letter that is
// its "mirror image" in the alphabet.
// For example, 'a' becomes 'z', 'b' becomes 'y', and so on.
func ReverseAlphabetValue(ch rune) rune {
	// Calculate the "mirror image" of the letter by subtracting the difference between
	// 'ch' and 'a' from 'z'.
	return 'z' - (ch - 'a')
}
