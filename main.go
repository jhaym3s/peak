package main

import (
	"fmt"
	"strconv"
)


type Day int

const (
	Monday Day = iota // iota = 0
	Tuesday Day = iota     // iota = 1
	Wednesday Day = iota       // iota = 2
	Thursday Day = iota          // iota = 3
	Friday Day = iota            // iota = 4
	Saturday Day = iota          // iota = 5
	Sunday Day = iota            // iota = 6
)

const ( 
	_ = iota // iota = 0 — discarded with blank identifier
	Low // iota = 1
	Medium // iota = 2 
	High // iota = 3 
)

const ( 
_ = iota // 0 — skipped
KB = 1 << (10 * iota) // 1 << 10 = 1,024
MB // 1 << 20 = 1,048,576 
GB // 1 << 30 = 1,073,741,824 
TB // 1 << 40 = 1,099,511,627,776 
)

type Permission uint

const (
    Read    Permission = 1 << iota // 1 << 0 = 1
    Write                          // 1 << 1 = 2
    Execute                        // 1 << 2 = 4
)

	var a int = 10
	var b  = "Camel"
	//name := "Jhaymes" // this only works inside a function. not package level

func main()  {
	var integer int = 100
	var decimal float64 = 3.14
	var boolean bool = true
	var str string = "Go is awesome"

	// and the zero values are 0, 0.0, false, and "" respectively.
	fmt.Println("Integer:", integer)
	fmt.Println("Decimal:", decimal)
	fmt.Println("Boolean:", boolean)
	fmt.Println("String:", str)

	var number int = 42
	var strInt string = "3"
	var strNumber string = fmt.Sprintf("%d", number) // Convert int to string
	var double float64 = float64(number) // Convert int to float64
	intfromStr, _ := strconv.Atoi(strInt) // Convert string to int
	inttoStr := strconv.Itoa(number) // Convert int to string

	fmt.Println("Original number:", number)
	fmt.Println("String representation of number:", strNumber)
	fmt.Println("Double of the number:", double)
	fmt.Println("Integer from string:", intfromStr)
	fmt.Println("Integer to string:", inttoStr)


	fmt.Println("Days of the week:")
	fmt.Println("Monday:", Monday)
	fmt.Println("Tuesday:", Tuesday)
	fmt.Println("Wednesday:", Wednesday)
	fmt.Println("Thursday:", Thursday)
	fmt.Println("Friday:", Friday)
	fmt.Println("Saturday:", Saturday)
	fmt.Println("Sunday:", Sunday)

	fmt.Println("Priority levels:")
	fmt.Println("Low:", Low)
	fmt.Println("Medium:", Medium)
	fmt.Println("High:", High)

	fmt.Println("Storage sizes:")
	fmt.Println("KB:", KB)
	fmt.Println("MB:", MB)
	fmt.Println("GB:", GB)
	fmt.Println("TB:", TB)

	fmt.Println("Permissions:")
	fmt.Println("Read:", Read)
	fmt.Println("Write:", Write)
	fmt.Println("Execute:", Execute)

	perms := Read | Write
    fmt.Println(perms) // 3
    if perms&Write != 0 {
        fmt.Println("has write permission")
    }

}


