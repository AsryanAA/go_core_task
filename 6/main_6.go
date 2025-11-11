package main

import (
	"math/rand"
	"time"
)

func RandomGenerator(n, min, max int) <-chan int {
	ch := make(chan int)

	go func() {
		rand.NewSource(time.Now().UnixNano())

		for i := 0; i < n; i++ {
			ch <- rand.Intn(max-min) + min
		}

		close(ch)
	}()

	return ch
}
