package main

import (
	"fmt"
	"errors"
)


func validait_user (age int, salery int, level int) (int, error){
	if age < 18 || salery < 15 || level < 600 {
		return 0, errors.New("your validation test Failed")
	} 
	fmt.Println("validion test paees you got the loan") 
	return age, nil
}

func main () {
	result, err := validait_user(20, 20, 600)

	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Result:", result)
}