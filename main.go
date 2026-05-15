package main

import (
	"fmt"
)


var x int = 20


type User struct {
	Name string
	Age int
	gender *string
}

type Node struct{ 
	Val int 
}

func (n *Node) Value() int { 
	if n == nil { return 0 } 
	return n.Val }


func main()  {
		u1 := User{Name: "Alice", Age: 30}
		fmt.Printf("User: %+v\n", u1) //User: {Name:Alice Age:30 gender:<nil>}


		nums := []int{1, 2, 3}
		ptrs := []*int{}

		for _, n := range nums {
			ptrs = append(ptrs, &n) // &n is the address of the loop variable
			fmt.Println("ptrs", ptrs) // ptrs [0xc0000160b8 0xc0000160b8 0xc0000160b8]
		}


		
		y := &x
		fmt.Printf("The address of x is %d\n",y)
		fmt.Printf("getting x value from address is %d\n",*y)
		fmt.Printf("The value of x is %d\n",x)
		x = 30
		fmt.Printf("The value of x is %d\n",x)
		changeX()
		number := 5
		doubleX(number)
		fmt.Printf("The value of number is %d\n",number)
		// The value of number is 5 is printed because the doubleX function takes a copy of the value of number and modifies it, but does not affect the original variable in the main function.
	}

	func changeX()  {
		x = 40
		fmt.Printf("The value of x is %d\n",x)
		// The value of x is 40 is printed because x is a global variable and can be accessed and modified by any function in the program.
	}



//MARK: wHEN TO USE POINTERS IN GO

//MARK: Mutation needed
//A method or function must modify the original struct — use a pointer receiver or pointer param.

//EXAMPLE
	func doubleX(w int)  {
		w = w * 2
		fmt.Printf("The value of w is %d\n",w)
		// The value of w is 10 is printed because the doubleX function takes a copy of the value of number (which is 5) and modifies it, but does not affect the original variable in the main function.
	}


//MARK: Large structs
// Avoid copying big structs on every function call. A pointer is always 8 bytes regardless of struct size.

type UserProfile struct {
    Name        string
    Bio         string
    Avatar      [1024]byte   // 1KB of image data
    Posts       [500]string  // 500 posts
    Followers   [10000]int   // 10,000 follower IDs
    Settings    [100]string  // 100 settings
    // ... total: potentially hundreds of MB 
}

// WITHOUT pointer — full struct copied every single call
func getUserAge(u UserProfile) string { return u.Name }
func validate(u UserProfile) bool    { return u.Name != "" }
func saveToDb(u UserProfile)         { /* ... */ }
func sendEmail(u UserProfile)        { /* ... */ }

//  profile := UserProfile{ /* hundreds of KB */ }

// getUserAge(profile)  // copy #1 — hundreds of KB
// validate(profile)    // copy #2 — hundreds of KB
// saveToDb(profile)    // copy #3 — hundreds of KB
// sendEmail(profile)   // copy #4 — hundreds of KB



// WITH pointer — only 8 bytes passed every call

// func getUserAge(u *UserProfile) string { return u.Name }
// func validate(u *UserProfile) bool    { return u.Name != "" }
// func saveToDb(u *UserProfile)         { /* ... */ }
// func sendEmail(u *UserProfile)        { /* ... */ }

// profile := UserProfile{ /* hundreds of KB */ }

// getUserAge(&profile)  // 8 bytes passed
// validate(&profile)    // 8 bytes passed
// saveToDb(&profile)    // 8 bytes passed
// 	sendEmail(&profile)   // 8 bytes passed

//MARK: Optional values
//A *string can be nil (absent) or point to a value. A plain string can't express "not set".

//MARK: check user := User struct up 




// MARK: stacks and Heaps
//Stack: local variables, function calls, return addresses. Fast access, limited size.
//Heap: dynamically allocated memory (e.g., via new or make). Larger, but slower access. Used for data that outlives function calls or is too big for the stack.