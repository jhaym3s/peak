package main

import (
	"fmt"
	"sync"
	"time"
)




func main() { 
var wg sync.WaitGroup 
 for i := 0; i < 5; i++ {
  wg.Add(1) // increment counter before launching
  // the number of goroutines should match the number of wg.Done() calls
  go func(id int) {
  defer wg.Done() // decrement when goroutine finishes
  fmt.Println("worker", id, "done") }(i) }
  wg.Wait() // blocks until counter reaches 0
  fmt.Println("all workers done") 

  cha := make(chan int)

go func() {
    fmt.Println("before send")
    cha <- 42               // BLOCKS HERE — nobody receiving yet
    fmt.Println("after send") // only prints after main receives
}()

time.Sleep(2 * time.Second) // simulate main doing other work
fmt.Println("about to receive")
v := <-cha                  // goroutine unblocks the moment this runs
fmt.Println("received", v)

//before send
// 2 seconds pass...
// about to receive
// after send
// received 42


  // Create an unbuffered channel of ints
	  ch := make(chan int)
	  for i := 0; i < 5; i++ {
	    go func(id int) {
	      ch <- id // send id to channel
	    }(i)
		val := <-ch // receive from channel
		fmt.Println("received", val)
		}



		ch2 := make(chan int) 
		go func() { 
			for i := 0; i < 3; i++ { 
				ch2 <- i 
			}
		close(ch2) // signal: no more values
		}()
		for v := range ch2 { // exits automatically when channel closes
			_, ok := <-ch2 // ok is false if channel is closed
			if !ok {
				fmt.Println("channel closed")
				break
			}
		fmt.Println("received2", v) // 0, 1, 2 
		}


		//MARK: BUFFER
		// Create a buffered channel of ints with capacity 3
		// Buffered channel with capacity 3
		chbuff := make(chan string, 4)// These don't block — buffer absorbs them 
		chbuff <- "first" 
		chbuff <- "second" 
		chbuff <- "third" 
		chbuff <- "fourth" 
		fmt.Println(<-chbuff) // "first" 
		fmt.Println(<-chbuff) // "second" 
		fmt.Println(<-chbuff) // "third"
		fmt.Println(<-chbuff) // "third"


		//MARK: SELECT
		//select is like a switch but for channels — it waits for whichever channel is ready first

		ch1 := make(chan string) 
		ch3 := make(chan string) 
		go func() { ch3 <- "two2 select" }()
		go func() { ch1 <- "one select" }() 
		
		select {
		case msg := <-ch3: fmt.Println("received from ch3:", msg) 
		case msg := <-ch1: fmt.Println("received from ch1:", msg) 
	}

	select { 
		case ch <- 2: 
		fmt.Println("sent")
		default:
		fmt.Println("channel full, dropped") 
	}

	done := make(chan struct{}) 
	go func() { 
		for { select {
		case <-done:
		fmt.Println("shutting down") 
		return 
		default:  fmt.Println("working...") } 
		} }() 
		//time.Sleep(1 * time.Second) 
		close(done) // closing broadcasts to ALL receivers
		}