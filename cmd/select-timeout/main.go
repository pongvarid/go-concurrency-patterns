
package main

import (
    "fmt"
    "time"
)

func main() {
    ch := make(chan int)

    go func() {
        time.Sleep(1500 * time.Millisecond)
        ch <- 42
    }()

    select {
    case v := <-ch:
        fmt.Println("got:", v)
    case <-time.After(1 * time.Second):
        fmt.Println("timeout after 1s")
    }
}
