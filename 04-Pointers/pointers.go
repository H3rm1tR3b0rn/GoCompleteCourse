package main

import "fmt"

func main() {
	var age int = 32 // regular variable
	var adult_years int
	var agePointer *int = &age

	fmt.Printf("Age: %d\n", age)

	adult_years = getAdultYears(agePointer)

	fmt.Println("--------------------")

	fmt.Printf("Age: %d\n", age)
	fmt.Printf("Adult Years: %d\n", adult_years)

}

func getAdultYears(age *int) int {
	*age = *age - 18
	return *age
}
