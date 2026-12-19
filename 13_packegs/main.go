package main

import (
	"calculator/mathopr"
	"fmt"
)

func main () {
	mathResult := mathopr.Add(1, 4)
	tracResult := mathopr.Subtrac(1, 4)

	fmt.Println(mathResult)
	fmt.Println(tracResult)
}
