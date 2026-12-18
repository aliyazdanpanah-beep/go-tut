package main

import (
	"errors"
	"fmt"
)

type Employer struct {
	ID     int
	Name   string
	Age    int
	Salery int
	Level  int
}

func createUser() []*Employer {
	employers := []*Employer{
		{ID: 1, Name: "Ali", Age: 20, Salery: 45000, Level: 1},
		{ID: 2, Name: "Sarah", Age: 22, Salery: 45000, Level: 1},
		{ID: 3, Name: "Reza", Age: 25, Salery: 45000, Level: 1},
	}

	return employers
}

func updateSalery(employee *Employer, newSalery int) error{
	if employee.Salery <= 0 {
		return errors.New("Employer salery is not defund")
	}
	employee.Salery = newSalery

	return nil
}

func premoteEmployer(employer *Employer, newLevel int) error {
	if employer.Age < 18 {
		return errors.New("Employer age is under rated")
	}
	employer.Level = newLevel

	return nil
}

func main() {
	employers := createUser()

	if err := updateSalery(employers[0], 55000); err != nil {
		fmt.Println("Error", err)
	} else {
		fmt.Println("Employer update salery succsesfully")
	}

	if err := premoteEmployer(employers[2], 2); err != nil {
		fmt.Println("Error", err)
	} else {
		fmt.Println("Employer premote succsesfully")
	}

	for _, employers := range employers {
		fmt.Println(employers.Name, employers.Salery, employers.Level)
	}
}
