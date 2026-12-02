// Go 1.23.3
package main

import "fmt"

func demoRendezvous() string {
    done := make(chan struct{})
    var msg string
    go func() {
        msg = "hello from goroutine"
        close(done) // 写完 msg 之后才 close
    }()
    <-done // 阻塞，直到 goroutine 真正写完并 close
    return msg // 此时 msg 一定可见，不需要 mutex
}

func main() {
    fmt.Println(demoRendezvous())
}
