package main

import (
	"errors"
	"fmt"
)

type error interface {
	Error() string
}

// MARK: - %V and %w Both format an error's message into a new error string, but they differ in one critical way: %w preserves the original error, %v discards it.
// this if for wrapping errors, which is a common pattern in Go for adding context to an error while still retaining the original error for later inspection. When you use %w, you can later check if the original error is present in the wrapped error using errors.Is or errors.As, which allows for more robust error handling. On the other hand, %v simply formats the error message into a new string and does not retain any information about the original error, making it less useful for error handling and debugging.

func main()  {
		
	err1 := errors.New("something went wrong")//Fixed message that never changes. Good for sentinel errors (see next tab).
	// fmt.Errorf — formatted message with context
	err2 := fmt.Errorf("user %d not found", 24)//Dynamic message that can include context. Good for wrapping other errors with additional information.
	// Both satisfy the error interface 
	fmt.Println(err1.Error()) // "something went wrong" 
	fmt.Println(err2) // fmt auto-calls .Error()





	var ErrNotFound = errors.New("not found") // Wrapped three layers deep 
	err := fmt.Errorf("layer3: %w", fmt.Errorf("layer2: %w", fmt.Errorf("layer1: %w", ErrNotFound)))
	fmt.Println(errors.Is(err, ErrNotFound)) // true — unwraps all layers
	fmt.Println(err == ErrNotFound) // false — only checks the surface
	fmt.Println(err) // "layer3: layer2: layer1: not found"
	}




	//errors.Is — is this specific error in the chain?
	//errors.As — is there an error of this type in the chain?

