
package main

import (
    "fmt"
    "sync"
)

func main() {
    jobs := make(chan int)
    results := make(chan int)

    // fan-out: 3 workers
    var wg sync.WaitGroup
    worker := func(id int) {
        defer wg.Done()
        for j := range jobs {
            results <- j * j
        }
    }
    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go worker(i)
    }

    // feed jobs
    go func() {
        for j := 1; j <= 10; j++ {
            jobs <- j
        }
        close(jobs)
        wg.Wait() // wait workers finish
        close(results)
    }()

    // fan-in: collect
    sum := 0
    for r := range results {
        sum += r
    }
    fmt.Println("sum of squares:", sum)
}
