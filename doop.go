package sprint

// Doop performs a mathematical operation on two integers based on the provided operator.
// It takes two integers (a and b) and a string (op) representing the operation. It returns the result of the operation.
func Doop(a int, op string, b int) int {
	// Use a switch statement to handle different operations based on the value of 'op'
	switch op {
	case "+":
		// If 'op' is "+", return the sum of a and b
		return a + b
	case "-":
		// If 'op' is "-", return the difference between a and b
		return a - b
	case "/":
		// If 'op' is "/", check if b is 0 to avoid division by zero
		if b == 0 {
			// If b is 0, return 0 to indicate an error
			return 0
		}
		// Otherwise, return the result of dividing a by b
		return a / b
	case "*":
		// If 'op' is "*", check if b is 0 to handle a special case
		if b == 0 {
			// If b is 0, return 0, though multiplication by 0 is generally 0
			return 0
		}
		// Otherwise, return the result of multiplying a by b
		return a * b
	case "%":
		// If 'op' is "%", check if b is 0 to avoid modulo by zero
		if b == 0 {
			// If b is 0, return 0 to indicate an error
			return 0
		}
		// Otherwise, return the remainder when a is divided by b
		return a % b
	}

	// If 'op' does not match any of the cases, return 0 as a default value
	return 0
}
