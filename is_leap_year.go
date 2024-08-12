package sprint

// IsLeapYear checks if a given year is a leap year.
// It returns true if the year is a leap year and false otherwise.
func IsLeapYear(year int) bool {
	// A year is a leap year if it is divisible by 4
	if year%4 == 0 {
		// However, if it is also divisible by 100, it must also be divisible by 400 to be a leap year
		if year%100 == 0 {
			return year%400 == 0
		}
		// If it is divisible by 4 but not by 100, it is a leap year
		return true
	}
	// If it is not divisible by 4, it is not a leap year
	return false
}
