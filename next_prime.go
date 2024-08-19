package sprint

func NextPrime(n int) int {
	// Start with n or the next number if n is less than 2
	if n < 2 {
		return 2
	}

	// Increment until the next prime is found
	for {
		if IsPrimeN(n) {
			return n
		}
		n++
	}
}

func IsPrimeN(n int) bool {
	// Handle edge cases
	if n <= 1 {
		return false
	}

	if n == 2 {
		return true // 2 is the only even prime number
	}

	if n%2 == 0 {
		return false // no other even number can be prime
	}

	// Start checking divisibility from 3, up to the square root of n
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}
