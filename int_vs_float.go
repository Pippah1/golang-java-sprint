package sprint

import "fmt"

func IntVsFloat(i int, f float32) string {
    if float32(i) > f {
        fmt.Println("Integer")
        return "Integer"
    } else if f > float32(i) {
        fmt.Println("Float")
        return "Float"
    } else {
        fmt.Println("Same")
        return "Same"
    }
}