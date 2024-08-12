package sprint

// ShiftBy shifts a lowercase letter by a specified number of steps within the alphabet.
// If the input rune 'r' is not a lowercase letter, it returns the original rune unchanged.
func ShiftBy(r rune, step int) rune {
	// Check if the rune 'r' is a lowercase letter between 'a' and 'z'
	if r >= 'a' && r <= 'z' {
		// Calculate the new position by shifting 'r' within the alphabet
		// 'r - 'a'' gives the position of 'r' relative to 'a' (e.g., 'a' is 0, 'b' is 1)
		// Add 'step' to this position, then use modulo 26 to wrap around the alphabet if necessary
		// Add 'a' to convert back to the correct rune and return the result
		return rune('a' + (int(r-'a')+step)%26)
	} else {
		// If 'r' is not a lowercase letter, return it unchanged
		return r
	}
}
