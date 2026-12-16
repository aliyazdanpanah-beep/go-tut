package main

import "fmt"

// var score int = 90

func main () {
	if  score := 50; score < 0 || score > 100 {
		fmt.Println("Error: score must between 0-100")
	} else if score >= 90 && score <= 100 {
		fmt.Println("You got A")
	} else if score >= 80 && score <= 89 {
		fmt.Println("You got B")
	} else if score >= 50 && score <= 79 {
		fmt.Println("You got C")
	} else {
		fmt.Println("You fail !")
	}

	light := "green"

	switch light {
	case "green":
		fmt.Println("Go!!!")

	case "yellow":
		fmt.Println("Be cearfull!!!")

	case "red":
		fmt.Println("Stop!")

	default:
		fmt.Println("Broken light!")
	}
}