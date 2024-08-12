<<<<<<< HEAD
package sprint

func SimpleStrToInt(s string) int {
	result := 0

	for i := 0; i < len(s); i++ {

		char := s[i]

		if char >= '0' && char <= '9' {

			digit := int(char - '0')

			result = result*10 + digit
		} else {

			return 0
		}

	}

	return result
}
=======
package sprint

func SimpleStrToInt(s string) int {
	result := 0

	for i := 0; i < len(s); i++ {

		char := s[i]

		if char >= '0' && char <= '9' {

			digit := int(char - '0')

			result = result*10 + digit
		} else {

			return 0
		}

	}

	return result
}
>>>>>>> refs/remotes/origin/main
