package sprint

// AlphabetMastery returns a substring of the alphabet based on the input number n.
// It takes an integer n and returns the first n letters of the alphabet as a string.
func AlphabetMastery(n int) string {

	// Define a string containing all the letters of the alphabet
	alphabet := "abcdefghijklmnopqrstuvwxyz"

	// Return the first n letters of the alphabet
	// alphabet[:n] creates a substring from the start up to the nth letter
	return alphabet[:n]
}
