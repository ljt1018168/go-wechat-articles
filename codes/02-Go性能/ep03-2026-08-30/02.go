package main

import "testing"

var sink string

func BenchmarkConcat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = buildConcat(fields)
	}
}

// BenchmarkSprintf / BenchmarkBuilder / BenchmarkBuilderGrow 同理，略
