package main

import "fmt"

type Rectangel struct {
	width	float64
	height	float64
}

func (r Rectangel) Area() float64 {
	return r.height * r.width
}

func main () {
	rect1 := Rectangel{width: 1, height: 2}
	rect2 := Rectangel{width: 4, height: 4}

	fmt.Println("Area 1:", rect1.Area())
	fmt.Println("Area 2:", rect2.Area())
}