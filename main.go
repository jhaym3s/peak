package main

import (
	"math/rand"
	"fmt"
)

func main()  {
	var x uint64 = 10
	var y uint64 = 20

	fmt.Println("Unsigned result", returnUnsigned(x,y))
	fmt.Println("Jhaymes user id", rand.Intn(100))

}

func returnUnsigned(x,y uint64) uint64 {
	return x - y
}

