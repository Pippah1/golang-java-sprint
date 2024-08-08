package sprint

import "fmt"

func Combinations() string {
	result := ""
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			for k := 0; k < count; k++; i < j < k {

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