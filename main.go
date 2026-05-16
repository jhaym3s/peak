package main

import "fmt"




func main() {
	
	fmt.Println("this is a print statement")

	go sum()

	go func ()  {
		fmt.Println("this is an anonymous function")
	}()
}

func sum() {
	fmt.Println("this is a sum function")
}