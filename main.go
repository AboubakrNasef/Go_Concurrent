package main

import (
	"fmt"
	"sync"

	wrkG "goConcurrent/waitGroup"
)

func main() {
	var wg sync.WaitGroup
	words := []string{"Hello", "World", "from", "Go", "Goroutines", "Concurrency", "is", "fun!"}
	for i, x := range words {
		wg.Add(1) // Increment the WaitGroup counter
		go wrkG.Worker(i, x, &wg)
	}
	wg.Wait() // Wait for all goroutines to finish
}

func print(s string) {
	fmt.Println(s)
}
