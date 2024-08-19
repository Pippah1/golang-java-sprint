package sprint

func IsPrime(n int) bool {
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
