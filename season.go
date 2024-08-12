package sprint

// Season takes a month as input and returns the corresponding season as a string.
// If the month is not recognized, it returns "invalid input" followed by the month.
func Season(month string) string {
	// Use a switch statement to match the input month with its corresponding season
	switch month {
	case "jan", "feb", "dec":
		// If the month is January, February, or December, return "winter"
		return "winter"

	case "mar", "apr", "may":
		// If the month is March, April, or May, return "spring"
		return "spring"

	case "jun", "jul", "aug":
		// If the month is June, July, or August, return "summer"
		return "summer"

	case "sep", "oct", "nov":
		// If the month is September, October, or November, return "autumn"
		return "autumn"

	default:
		// If the input month doesn't match any case, return an "invalid input" message
		return "invalid input: " + month
	}
}
