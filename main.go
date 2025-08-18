package main

import (
	"fmt"
	"time"
)

func main() {
	go print("Hello, World! 1\n")
	go print("Hello, World! 2 \n")
	go print("Hello, World! 3 \n")

	time.Sleep(1 * time.Second) // Wait for goroutines to finish
}

func print(s string) {
	fmt.Println(s)
}
