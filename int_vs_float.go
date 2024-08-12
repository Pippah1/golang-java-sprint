package sprint

// IntVsFloat compares an integer and a float32 number.
// It returns "Integer" if the integer is greater than the float,
// "Float" if the float is greater than the integer,
// or "Same" if they are equal.
func IntVsFloat(i int, f float32) string {
	// Convert the integer 'i' to a float32 and compare it with 'f'
	if float32(i) > f {
		// If the converted integer is greater than the float, return "Integer"
		return "Integer"
	} else if f > float32(i) {
		// If the float is greater than the converted integer, return "Float"
		return "Float"
	} else {
		// If they are equal, return "Same"
		return "Same"
	}
}
