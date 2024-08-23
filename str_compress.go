package sprint

import (
	"fmt"
)

func StrCompress(input string) string {
	if len(input) == 0 {
		return ""
	}

	var compressed string
	count := 1

	for i := 1; i < len(input); i++ {
		if input[i] == input[i-1] {
			count++
		} else {
			if count > 1 {
				compressed += fmt.Sprintf("%d%c", count, input[i-1])
			} else {
				compressed += string(input[i-1])
			}
			count = 1
		}
	}

	if count > 1 {
		compressed += fmt.Sprintf("%d%c", count, input[len(input)-1])
	} else {
		compressed += string(input[len(input)-1])
	}

	return compressed
}
