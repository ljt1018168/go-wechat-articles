// Go 1.23.3
package main

import (
	"fmt"
	"sync"
)

func main() {
	var n int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				n++ // 读-改-写，非原子，典型的 data race
			}
		}()
	}
	wg.Wait()
	fmt.Println("racy result =", n, "(期望 50000)")
}
