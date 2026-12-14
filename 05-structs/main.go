package main

import (
	u "05-structs/UserData"
	"fmt"
)

func main() {
	var firstName string
	var lastName string
	var user1 *u.UserData
	var err error

	fmt.Print("Your first name: ")
	fmt.Scanln(&firstName)
	fmt.Print("Your last name: ")
	fmt.Scanln(&lastName)

	user1, err = u.New(firstName, lastName)

	if err != nil {
		fmt.Println(err)
		return
	}

	(*user1).OutputUserDetails()

}
