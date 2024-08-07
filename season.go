package sprint

import "fmt"

func Season(month string) string {
	  switch month {
	case("jan", "feb", "dec"):
		return "winter"
	  
	case("mar", "apr", "may"): 
		return "spring"
	  
	case("jun", "jul", "aug"):
		return "summer"   
	  
	case("sep", "oct", "nov"):
		return "fall"

	default: return fmt.Sprintf("invalid input: %s", month)  }
}