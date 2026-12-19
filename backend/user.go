package main

import "strings"

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (u *User) Validate() map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(u.FirstName) == "" {
		errs["first_name"] = "first_name is required"
	}
	if strings.TrimSpace(u.LastName) == "" {
		errs["last_name"] = "last_name is required"
	}
	return errs
}
