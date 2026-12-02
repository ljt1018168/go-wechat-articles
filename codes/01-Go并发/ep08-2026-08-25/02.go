// Go 1.23.3
package main

import (
	"fmt"
	"sync"
)

func main() {
	m := make(map[int]int)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			m[k] = k // 多条 goroutine 同时写同一个 map
		}(i)
	}
	wg.Wait()
	fmt.Println("done, len =", len(m))
}
