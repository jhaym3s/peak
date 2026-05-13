package main

import (
	"fmt"
)

type person struct {
	name string
	age  int
	Address Address
}

type Address struct {
	street string
	city   string
}

func main()  {

	//var arr = make([]int, 0)

	s := make([]int, 0, 5) // len=0, cap=5 — empty but pre-allocated
	list := []int{1, 2, 3, 4, 5}

	secondList := list[0:2]
	fmt.Println(secondList,s) //[1 2]

 cutAndJoinSlice()

//var bad map[string]int // don't write to this
 dictionary := map[string]int{
	"one": 1, "two": 2, "three": 3,"create": 4, "read": 5, "put": 6, "delete": 4,
}
	one, ok := dictionary["one"]
	if ok {
		fmt.Println(one) // 1
	}
		fmt.Println(dictionary["one"])

		for key, val := range dictionary { fmt.Println(key, val) } // Order is random every run



		words := []string{"go", "is", "great", "go"} 

		count := make(map[string]int) // the zero value of int is 0, so we can increment without initialization
		for i, w := range words {
			count[w]++ // safe — missing key returns 0, then increments
			fmt.Printf("%d: %s -> %d\n", i, w, count[w])
		} // count = {"go":2, "is":1, "great":1}



		u1 := person{name: "Alice", age: 30, Address: Address{street: "123 Main St", city: "Anytown"}}

		u1.name = "Bob"
		fmt.Println(u1) // {Bob 40 {123 Main St Anytown}}
		attemptAgeChange(u1) // This will not change u1's age and u1 will still have age 30 because the person struct is passed by value to the changeAge function, meaning a copy of u1 is created and modified within the function, leaving the original u1 unchanged.
		fmt.Println(u1) // {Bob 40 {123 Main St Anytown}}
		changeAge(&u1) // This will change u1's age because it's passed by reference meaning a pointer to u1 is passed to the changeAge function, allowing the function to modify the original u1's age.
		fmt.Println(u1) // {Bob 25 {123 Main St Anytown}}

}

func attemptAgeChange(user person)  {
	user.age = 40
}

func changeAge(user *person)  {
	user.age = 25
}


func cutAndJoinSlice(){
		list := []int{1, 2, 3, 4, 5}

		first := append(list[0:2],9) // [1 2]
		second := list[3:5] // [4 5]

		full := append(first, second...) // [1 2 9 4 5]

		fmt.Println(full)
		
}


