package main

import "fmt"

func main () {
	var numbers  [3] int

	numbers [0] = 1
	numbers [1] = 2
	numbers [2] = 3

	names := [2]string{"Ali", "Fatima"}

	slices := [ ]int{1, 2, 3, 4, 5}

	users := make( [] string, 5) 
	users = append(users, "Nima", "Reza")

	myUser := users[5:]

	fmt.Println(numbers)
	fmt.Println(names)
	fmt.Println(slices)
	fmt.Println(users)
	fmt.Println(myUser)
}