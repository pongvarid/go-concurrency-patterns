
package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
    jobs := make(chan int)
    results := make(chan string, 16)

    var wg sync.WaitGroup
    worker := func(id int) {
        defer wg.Done()
        for j := range jobs {
            time.Sleep(100 * time.Millisecond)
            results <- fmt.Sprintf("worker %d processed %d", id, j)
        }
    }

    // start workers
    for i := 1; i <= 4; i++ {
        wg.Add(1)
        go worker(i)
    }

    // send jobs
    go func() {
        defer close(jobs)
        for j := 1; j <= 12; j++ { jobs <- j }
    }()

    // close results after workers are done
    go func() {
        wg.Wait()
        close(results)
    }()

    for r := range results {
        fmt.Println(r)
    }
}
