package main

import "fmt"

func main() {
	var a int
	fmt.Print("Enter your number : ")
	fmt.Scan(&a)

	if a < 0{
		fmt.Print("please enter positive ")
	}else if a%2==0{
		fmt.Print("this number is even")
	}else {
		fmt.Print("the number is odd ")
	}
}