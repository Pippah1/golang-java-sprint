<<<<<<< HEAD
package sprint

func StrToInt(s string) int {
	// Initialize result and sign variables
	result := 0
	sign := 1
	started := false

	// Loop through each character in the string
	for i := 0; i < len(s); i++ {
		char := s[i]

		// Check for leading whitespace
		if !started && char == ' ' {
			continue
		}

		// Handle leading '+' or '-' sign
		if !started {
			if char == '+' {
				sign = 1
				started = true
				continue
			} else if char == '-' {
				sign = -1
				started = true
				continue
			}
		}

		// Convert digit characters to integer
		if char >= '0' && char <= '9' {
			started = true
			digit := int(char - '0')
			result = result*10 + digit
		} else {
			// Return 0 for invalid input
			return 0
		}
	}

	// Return the result with the appropriate sign
	return result * sign
}
=======
package sprint

func StrToInt(s string) int {
    // Initialize result and sign variables
    result := 0
    sign := 1
    started := false

    // Loop through each character in the string
    for i := 0; i < len(s); i++ {
        char := s[i]

        // Check for leading whitespace
        if !started && char == ' ' {
            continue
        }

        // Handle leading '+' or '-' sign
        if !started {
            if char == '+' {
                sign = 1
                started = true
                continue
            } else if char == '-' {
                sign = -1
                started = true
                continue
            }
        }

        // Convert digit characters to integer
        if char >= '0' && char <= '9' {
            started = true
            digit := int(char - '0')
            result = result*10 + digit
        } else {
            // Return 0 for invalid input
            return 0
        }
    }

    // Return the result with the appropriate sign
    return result * sign
}
>>>>>>> refs/remotes/origin/main
