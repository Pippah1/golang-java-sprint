package sprint

import "fmt"

type Point struct {
	X    float32
	Y    float32
	Text string
}

func MakePoint(x, y float32, text string) Point {
	return Point{
		X:    x,
		Y:    y,
		Text: text,
	}
}

func PointText(p Point) Point {
	sen := fmt.Sprintf("Text at (%v, %v)\n", p.X, p.Y)
	return Point{
		X:    p.X,
		Y:    p.Y,
		Text: sen,
	}
}
