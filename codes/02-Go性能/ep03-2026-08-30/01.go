package main

import (
	"fmt"
	"strings"
)

var fields = []string{
	"ts=2026-08-30T08:00:00Z", "level=info", "method=GET",
	"path=/api/v1/orders", "status=200", "cost=13ms",
	"trace=8f2c1d9e", "uid=100234", "ua=curl/8.7.1",
}

// buildConcat：最直觉的写法，字符串累加。
func buildConcat(f []string) string {
	s := ""
	for _, x := range f {
		s += x + " "
	}
	return s
}

// buildSprintf：看着「更 Go 一点」，其实更慢。
func buildSprintf(f []string) string {
	s := ""
	for _, x := range f {
		s = fmt.Sprintf("%s%s ", s, x)
	}
	return s
}

// buildBuilder：strings.Builder，但没预分配。
func buildBuilder(f []string) string {
	var b strings.Builder
	for _, x := range f {
		b.WriteString(x)
		b.WriteByte(' ')
	}
	return b.String()
}

// buildBuilderGrow：strings.Builder + 一次性 Grow 到目标容量。
func buildBuilderGrow(f []string) string {
	n := 0
	for _, x := range f {
		n += len(x) + 1
	}
	var b strings.Builder
	b.Grow(n)
	for _, x := range f {
		b.WriteString(x)
		b.WriteByte(' ')
	}
	return b.String()
}
