package main

import "fmt"

const TEXT string = "some text"
// const cant changed later (can use out of func) 


var AGE int = 19
// var can use out of func

func main()  {
	// var name string = "Ali" 
	// var age int = 20
	// var isMarried bool = false

	name := "Ali"
	age := 20
	isMarried := false
	// cant use out of func

	age = 21

	AGE = 20

	fmt.Println(" Name:", name)
	fmt.Println(" Age:", age)
	fmt.Println(" Merried:", isMarried)
	fmt.Println(AGE)
}