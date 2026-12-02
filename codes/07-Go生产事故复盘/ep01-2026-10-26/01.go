package main

import (
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/metrics"
	"time"
)

var keep []*time.Ticker

func heapObjects() uint64 {
	s := []metrics.Sample{{Name: "/gc/heap/objects:objects"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

func heapBytes() uint64 {
	s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

func main() {
	const n = 200000

	runtime.GC()
	runtime.GC()
	baseObj, baseBytes := heapObjects(), heapBytes()

	keep = make([]*time.Ticker, 0, n)
	for i := 0; i < n; i++ {
		keep = append(keep, time.NewTicker(time.Hour))
	}

	runtime.GC()
	runtime.GC()

	res := map[string]any{
		"n":                n,
		"objects_retained": int64(heapObjects()) - int64(baseObj),
		"bytes_retained":   int64(heapBytes()) - int64(baseBytes),
	}
	b, _ := json.Marshal(res)
	fmt.Println(string(b))
	runtime.KeepAlive(keep)
}
