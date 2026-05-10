package main

import (
	"fmt"
)



func main()  {
	ifElse()
	forLoopRange()
}


func ifElse(){
		var ageInt int
	fmt.Print("Enter your age: ")
 _, err := fmt.Scan(&ageInt)
if err != nil {
	defer fmt.Println("third") // runs last
	defer fmt.Println("second") // runs second
     defer fmt.Println("Invalid input. Please enter a valid age.")

    return
}

if ageInt >= 18 {
    fmt.Println("You are an adult.")
} else if ageInt >= 13 {
    fmt.Println("You are a teenager.")
} else {
    fmt.Println("You are a child.")
}
}


func forLoop(){
	for i := 0; i < 10; i++ { if i == 3 { continue } // skip 3 
	if i == 7 { break } // stop at 7 
	fmt.Println(i) // prints 0 1 2 4 5 6 
	}
}

func forLoopRange(){
	for i := range 10 { if i == 3 { continue } // skip 3 
	if i == 7 { continue } // since we use contiune it skips 7 but continues
	fmt.Println(i) // prints 0 1 2 4 5 6 
	}
}

func switchCondition(score uint){
	var day string
	switch day { 
		case "Monday": fmt.Println("start of week") 
		case "Friday": fmt.Println("almost weekend") 
		case "Saturday", "Sunday": fmt.Println("weekend")
		default: fmt.Println("midweek") 
	}

	switch { // no variable — each case is a condition
		case score >= 90: fmt.Println("A") 
		case score >= 80: fmt.Println("B") 
		case score >= 70: fmt.Println("C") 
		default: fmt.Println("F") 
	}
}
	

