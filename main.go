package main

import (
	"fmt"
)



func main()  {
 min,max  :=	nums(6, 3, 8, 1, 4, 9, 2, 5, 7)
	fmt.Printf("Min: %d, Max: %d\n", min, max)
}


func divide(a, b float64) (float64, error) {
if b == 0 { 
	return 0, fmt.Errorf("cannot divide by zero") 
	} 
return a / b, nil 
}

func minMax(nums []int) (min, max int) {
	min, max = nums[0], nums[0]
	for num := range nums{
		if num < min{
			min = num
		}
		if num > max{
			max = num
		}
	}

	return min, max
}

func nums(nums ...int) (min, max int) {
	min, max = nums[0], nums[0]
	for num := range nums{
		if num < min{
			min = num
		}
		if num > max{
			max = num
		}
	}

	return min, max
}
