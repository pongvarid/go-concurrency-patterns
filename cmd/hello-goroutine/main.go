package main

import (
	"fmt"
	"time"
)

func say(msg string) {
	for i := 1; i <= 3; i++ {
		fmt.Println(msg, i)
		time.Sleep(200 * time.Millisecond)
	}
}

func main() {
	go say("goroutine")
	say("nm main")
	// Note: program ends when main exits; here say("main") blocks long enough.
}
