package sprint

import "fmt"

func IntVsFloat(i int, f float32) string {
if i > f {
	fmt.Println ("Integer")
} else f > i {
	fmt.Println ("Float")
} else f = i {
	fmt.Println ("Same")
}
}