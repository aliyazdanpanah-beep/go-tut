package main

import "fmt"
import "strconv"

func main()  {

	var name string = "Ali"
	var age int = 20
	var isMarried bool = false

	fmt.Printf("Type of Name: %T \n ", name )
	fmt.Printf("Type of age: %T \n ", age )
	fmt.Printf("Type of Married: %T \n ", isMarried )

	multiline := `
		this is multiline
		string var for
		first time
	`
	fmt.Println("Multiline text:", multiline)
	fmt.Printf("Type of multiline %T \n", multiline)

	strScore := "100"
	myScore, err := strconv.Atoi(strScore)

	if err == nil {
		fmt.Printf("MyScore type: %T , value %v\n", myScore, myScore)
	}
	// nil = zero value
	// nil = null (JavaScript)

	numbers := 99.99

	fmt.Printf("Number type: %T , value %v\n", numbers, numbers)
	
	var number = int(numbers)

	fmt.Printf("Number type: %T , value %v\n", number, number)

}