package main

import "fmt"

func main () {
	colors := map[string] string {
		"red": "#ff0000",
		"grees": "#00ff00",
	}

	scors := make(map[string] int)

	scors["Ali"] = 20
	scors["Reza"] = 18

	fmt.Println(colors)
	fmt.Println(scors["Ali"])
}