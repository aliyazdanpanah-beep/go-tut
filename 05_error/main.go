package main

import  (
	"fmt"
	"errors"
)

// func area (a int, b int, c int) (int) {
// 	num := (a * b * c)

// 	return  num
// }

func divide (a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main () {
	// fmt.Println("Area:", area(2, 4, 4))

	result, err := divide(10, 0)

	if err != nil {		
		fmt.Println("Error:", err)
		return		
	}
	fmt.Println("Result:", result)
}
