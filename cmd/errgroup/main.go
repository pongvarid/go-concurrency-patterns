
package main

import (
    "context"
    "errors"
    "fmt"
    "time"

    "golang.org/x/sync/errgroup"
)

func fetch(ctx context.Context, id int) error {
    // simulate work
    select {
    case <-time.After(time.Duration(200+id*100) * time.Millisecond):
        if id == 2 {
            return errors.New("upstream failed on id=2")
        }
        fmt.Println("fetched", id)
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    g, ctx := errgroup.WithContext(ctx)
    for i := 0; i < 4; i++ {
        i := i
        g.Go(func() error { return fetch(ctx, i) })
    }

    if err := g.Wait(); err != nil {
        fmt.Println("group error:", err)
    } else {
        fmt.Println("all good")
    }
}
