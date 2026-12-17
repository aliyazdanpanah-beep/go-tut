package main

import (
	"fmt"
)

type Product struct {
	Name string
	Price int
	IsNew bool
}

func main () {
	p1 := Product {
		Name: "Macbook m5 2026",
		Price: 1200,
		IsNew: true,
	}

	fmt.Println(p1.Name)
	fmt.Println(p1.Price)
}