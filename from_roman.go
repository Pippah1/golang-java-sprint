package sprint

func FromRoman(s string) int {
	// result
	var result int = 0
	var charValue int = 0

	// roman to int map
	var romanToInt map[rune]int = map[rune]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	// iterate over string eg CXXVIII
	for i := 0; i < len(s); i++ {
		// convert the char at i to integer
		charValue = romanToInt[rune(s[i])]

		// if not last char and next char is greater, subtract
		if i+1 < len(s) && charValue < romanToInt[rune(s[i+1])] {
			result -= charValue
		} else {
			// Otherwise, add char value to result
			result += charValue
		}
	}

	return result
}
