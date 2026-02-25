package main

import "fmt"

func main() {
	a, b := 0, 1
	arr :=[]int{0,1}
	var limit int
	fmt.Print("Enter how many length :")
	fmt.Scan(&limit)

	if limit < 3 {
		fmt.Print("you can't choose less than 3")
	} else {
		for i := 2; i < limit; i++ {
			next := a + b
			arr=append(arr, next)
			a,b=b,next
		}
	}
	fmt.Print(arr)
}
