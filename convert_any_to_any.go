package main

import (
	"strings"
)

// ConvertAnyToAny converts a number `nbr` from `baseFrom` to `baseTo`
func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
	// Convert baseFrom and baseTo to integer bases
	baseFromLen := len(baseFrom)
	baseToLen := len(baseTo)

	// Convert `nbr` from baseFrom to base10 integer
	numBase10 := 0
	for i, digit := range nbr {
		// Find the value of the digit in baseFrom
		value := strings.Index(baseFrom, string(digit))
		if value == -1 {
			return "" // Invalid digit
		}
		numBase10 = numBase10*baseFromLen + value
	}

	// Special case for 0
	if numBase10 == 0 {
		return string(baseTo[0])
	}

	// Convert base10 integer to baseTo
	var result strings.Builder
	for numBase10 > 0 {
		remainder := numBase10 % baseToLen
		result.WriteByte(baseTo[remainder])
		numBase10 /= baseToLen
	}

	// Reverse the result
	resultStr := result.String()
	return reverse(resultStr)
}

// Reverse a string
func reverse(s string) string {
	n := len(s)
	rs := make([]rune, n)
	for _, r := range s {
		n--
		rs[n] = r
	}
	return string(rs[n:])
}
