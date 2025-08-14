
package main

import (
    "fmt"
    "time"
)

func main() {
    jobs := []int{1,2,3,4,5}
    limiter := time.NewTicker(300 * time.Millisecond)
    defer limiter.Stop()

    for _, j := range jobs {
        <-limiter.C
        fmt.Println("handling job", j, "at", time.Now().Format("15:04:05.000"))
    }
}
