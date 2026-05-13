package main

import (
	"fmt"
)

type user struct{
	name string 
	age int
}


type Rectangle struct { 
	Width, Height float64 
}

func main()  {

	fmt.Println("Hello, World!")

	rect := Rectangle{Width: 10, Height: 5} 
	fmt.Println(rect.Area()) // 50 
	fmt.Println(rect.Perimeter()) // 30


	d := Dog{Animal: Animal{
	Name: "Rex"}, 
	Breed: "Labrador"} // Dog "inherits" Animal's fields and methods 
	fmt.Println(d.Name) // "Rex" — promoted field 
	fmt.Println(d.Speak()) // "Rex makes a sound" — promoted method

}

func (r Rectangle) Area() float64 {
return r.Width * r.Height 
} 

func (r Rectangle) Perimeter() float64 { 
	return 2 * (r.Width + r.Height) 
	} 

	type Animal struct { 
		Name string 
	} 
	
	
	func (a Animal) Speak() string { return a.Name + " makes a sound" } 
	
	type Dog struct {
		Animal // embedded — no field name, just the type
		Breed string } 


