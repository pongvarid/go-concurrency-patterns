
package main

import "fmt"

func main() {
    ch := make(chan string) // unbuffered: send blocks until a receiver is ready

    go func() {
        ch <- "ping"
        ch <- "pong"
        close(ch) // sender closes to signal no more values
    }()

    for v := range ch {
        fmt.Println("received:", v)
    }
}
