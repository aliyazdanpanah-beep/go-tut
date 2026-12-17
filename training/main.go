package main

import (
	"fmt"
	"errors"
)

func validait_user (age int, salery int, level int) (int, error){
	if age < 18 {
		return 0, errors.New("your age is under rated")
	}
	if salery < 15 {
		return 0, errors.New("your salery is under rated")
	}
	if level < 600 {
		return 0, errors.New("your level is under rated")
	} else {
		fmt.Println("validation test passed you got the loan")
	}

	return 0, nil 
}

func main () {
	result, err := validait_user(20, 30, 600)

	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Result:", result)
}