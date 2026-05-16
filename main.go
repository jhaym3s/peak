package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")

	Sum([]int{1, 2, 3})        // 6
	Sum([]float64{1.1, 2.2}) // 3.3	
}


func Sum[T int | float64](s []T) T {
    var total T
    for _, v := range s { 
		total += v 
	}
	fmt.Println(total)
    return total
}