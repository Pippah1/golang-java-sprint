package sprint

// ReverseAlphabet generates a string containing the letters of the alphabet in reverse order,
// starting from 'z' and moving backwards by a specified step size.
// If the step is less than or equal to 0, it defaults to 1.
func ReverseAlphabet(step int) string {
	// If step is less than or equal to 0, set it to 1 to ensure proper iteration
	if step <= 0 {
		step = 1
	}

	// Initialize an empty string to build the result
	result := ""

	// Loop from ASCII value 122 ('z') down to 97 ('a') in decrements of 'step'
	for i := 122; i >= 97; i -= step {
		// Convert the current ASCII value to its corresponding character and append it to result
		result += string(rune(i))
	}

	// Return the final string containing the reversed alphabet with the specified step
	return result
}
