package UserData

import (
	"errors"
	"fmt"
	"time"
)

type UserData struct {
	firstName string
	lastName  string
	createdAt time.Time
}

func (user UserData) OutputUserDetails() {
	fmt.Println("FirstName:", user.firstName)
	fmt.Println("Last Name:", user.lastName)
	fmt.Println("Created At:", user.createdAt)
}

func New(firstName, lastName string) (user *UserData, err error) {
	if firstName == "" || lastName == "" {
		return nil, errors.New("First and Last must be.")
	}

	user = &UserData{
		firstName: firstName,
		lastName:  lastName,
		createdAt: time.Now(),
	}
	return user, nil
}
