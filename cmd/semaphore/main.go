
package main

import (
    "fmt"
    "time"
)

func main() {
    sem := make(chan struct{}, 3) // allow 3 concurrent tasks
    done := make(chan struct{})

    for i := 1; i <= 10; i++ {
        sem <- struct{}{} // acquire
        i := i
        go func() {
            defer func(){ <-sem }() // release
            fmt.Println("start", i)
            time.Sleep(400 * time.Millisecond)
            fmt.Println("done ", i)
            if i == 10 { close(done) }
        }()
    }

    <-done // wait until last task signals
    // Give time for other goroutines to print (not ideal in production).
    time.Sleep(100 * time.Millisecond)
}
