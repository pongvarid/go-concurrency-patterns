
package main

import "fmt"

func main() {
    ch := make(chan int, 2) // buffered: decouples sender/receiver
    ch <- 1
    ch <- 2
    // ch <- 3 // would block if buffer full and no receiver

    fmt.Println(<-ch)
    fmt.Println(<-ch)
}
