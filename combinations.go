package sprint

import "fmt"

func Combinations() string {
	result := ""
	for i := 0; i <= 7; i++ {
		for j := i + 1; j <= 8; j++ {
			for k := j + 1; k <= 9; k++ {

				pair := fmt.Sprintf("%03d %03d", i, j)

				if len(result) > 0 {
					result += ", "
				}
				
			}

			result += pair
			
		}
		
	}
	return result
}