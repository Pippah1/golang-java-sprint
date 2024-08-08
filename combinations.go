package sprint

import "fmt"

func Combinations() string {
	result := ""
	for i := 0; i <= 7; i++ {
		for j := i + 1; j <= 8; j++ {
			for k := j + 1; k <= 9; k++ {

				triplet := fmt.Sprintf("%03d %03d %03d", i, j, k)

				if len(result) > 0 {
					result += ", "
				}

				result += triplet

			}
		}
		
	}
	return result
}