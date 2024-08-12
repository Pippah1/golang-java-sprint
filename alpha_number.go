<<<<<<< HEAD
package sprint

func AlphaNumber(n int) string {
	// Handle negative numbers
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	// Handle the case when n is 0
	if n == 0 {
		return "a"
	}

	// Initialize an empty result string
	result := ""

	// Convert the number to the corresponding letter sequence
	for n > 0 {
		digit := n % 10
		letter := 'a' + rune(digit)
		result = string(letter) + result
		n /= 10
	}

	// Prepend the minus sign if the number was negative
	return sign + result
}
=======
package sprint

func AlphaNumber(n int) string {
	// Handle negative numbers
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	// Handle the case when n is 0
	if n == 0 {
		return "a"
	}

	// Initialize an empty result string
	result := ""

	// Convert the number to the corresponding letter sequence
	for n > 0 {
		digit := n % 10
		letter := 'a' + rune(digit)
		result = string(letter) + result
		n /= 10
	}

	// Prepend the minus sign if the number was negative
	return sign + result
}
>>>>>>> refs/remotes/origin/main
