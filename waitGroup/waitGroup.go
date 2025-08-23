package wrkG

import (
	"fmt"
	"sync"
)

func Worker(id int, s string, wg *sync.WaitGroup) {
	defer wg.Done() // Decrease counter when the goroutine completes

	fmt.Printf("Worker %d %s starting \n", id, s)
}
