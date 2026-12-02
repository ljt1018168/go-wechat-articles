// go version go1.23.3 darwin/arm64
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func newUserValue() User        { return User{Name: "alice", Age: 30} } // 返回值：多半留栈
func newUserPtr() *User         { return &User{Name: "bob", Age: 25} }  // 取地址返回：逃逸

func toInterface() {
	var u User
	fmt.Println(u) // 装进 interface{}：保守起见逃逸
}

func counter() func() int {
	n := 0
	return func() int { n++; return n } // 闭包捕获并返回：n 逃逸
}

func makeKnownNoEscape(n int) int { buf := make([]byte, 64); return int(buf[n%64]) } // 已知大小、不外泄：不逃逸
func makeUnknownEscape(n int) int { buf := make([]byte, n); return int(buf[0]) }     // 运行时大小：逃逸

func main() {
	_ = newUserValue()
	_ = newUserPtr()
	toInterface()
	c := counter()
	_ = c()
	_ = makeKnownNoEscape(3)
	_ = makeUnknownEscape(64)
	fmt.Println("done")
}
