package main

import (
	"fmt"
)

func main() {
	var a, b float32

	fmt.Print("Enter your number :")
	fmt.Scan(&a)
	fmt.Print("Enter your number :")
	fmt.Scan(&b)

	var choise string

	fmt.Printf("Enter your the choice :")
	fmt.Scan(&choise)
	switch choise {
	case "A":
		fmt.Printf("%f+%f=%f",a,b,a+b)
	case "B":
		fmt.Printf("%f-%f=%f",a,b,a+b)
	case "C":
		fmt.Printf("%f/%f=%f",a,b,a/b)
	case "D":
		fmt.Printf("%fX%f=%f",a,b,a*b)
	default :
		fmt.Printf("Enter the option only")
	}
}