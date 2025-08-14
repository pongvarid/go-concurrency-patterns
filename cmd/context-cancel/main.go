
package main

import (
    "context"
    "fmt"
    "time"
)

func longTask(ctx context.Context) error {
    ticker := time.NewTicker(200 * time.Millisecond)
    defer ticker.Stop()
    for i := 1; i <= 20; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-ticker.C:
            fmt.Println("working...", i)
        }
    }
    return nil
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
    defer cancel()

    if err := longTask(ctx); err != nil {
        fmt.Println("canceled:", err)
    } else {
        fmt.Println("done!")
    }
}
