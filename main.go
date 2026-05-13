package main

import (
	"fmt"
	"math"
)



func main()  {
		printInfo(Circle{Radius: 5}) // works 
		printInfo(Rect{Width: 3, Height: 4}) // if you comment out the Perimeter method for Rect, you get an error here because Rect no longer satisfies Shape

}

type Shape interface {
Area() float64 
Perimeter() float64 } // Any type with these two methods satisfies Shape 
type Circle struct { Radius float64 } 
type Rect struct { Width, Height float64 } 

func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius } 

func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius } 

func (r Rect) Area() float64 { return r.Width * r.Height } 

func (r Rect) Perimeter() float64 { return 2 * (r.Width + r.Height) } // A function that works on ANY Shape 

func printInfo(s Shape) { 
	fmt.Printf("area=%.2f perim=%.2f\n", s.Area(), s.Perimeter()) 
	} 
	
	
	