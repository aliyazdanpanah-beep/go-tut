package main

import "fmt"

// without pointers

// func changeAge (age int) {
// 	age = 50
// 	fmt.Println("Inside the function:", age)
// }

// func main () {
// 	myAge := 20
// 	changeAge(myAge)
// 	fmt.Println("age changed into:", myAge)
// }

// _______________--------------____________--------------___________

// with pointers
// pointers used for fast performance becuse the dont copy data pointers use data in memory of thah data

func changrAge(age *int) {
	*age = 50
	fmt.Println("inside of changeAge func:", age)
}

func main() {
	myAge := 20
	changrAge(&myAge)
	fmt.Println("outside of function:", myAge)
}

// _______________--------------____________--------------___________

// pointers errors in empty memory stats

// func main () {
// 	var ptr *int

// 	*ptr = 20

// 	fmt.Println(ptr)
// }
