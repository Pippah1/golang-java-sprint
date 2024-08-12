package sprint

import "math"

// Casting rounds a floating-point number to the nearest integer and converts it to an integer type.
// It takes a float64 number (n) and returns the rounded integer value.
func Casting(n float64) int {
	// Use math.Round to round the number to the nearest whole number
	// Convert the rounded number to an integer
	return int(math.Round(n))
}
