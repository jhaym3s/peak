package main

import (
	"fmt"
)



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

}


func cutAndJoinSlice(){
		list := []int{1, 2, 3, 4, 5}

		first := append(list[0:2],9) // [1 2]
		second := list[3:5] // [4 5]

		full := append(first, second...) // [1 2 9 4 5]

		fmt.Println(full)
		
}


