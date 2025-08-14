
package main

import "fmt"

// gen -> square -> filterEven forms a pipeline

func gen(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums { out <- n }
        close(out)
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for v := range in { out <- v * v }
        close(out)
    }()
    return out
}

func filterEven(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for v := range in {
            if v%2 == 0 { out <- v }
        }
        close(out)
    }()
    return out
}

func main() {
    for v := range filterEven(square(gen(1,2,3,4,5,6))) {
        fmt.Println(v)
    }
}
