package main

import (
	"strconv"
	"sync"
)

var lineBufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 160)
		return &b
	},
}

func renderLineFast(l AccessLog) string {
	bufp := lineBufPool.Get().(*[]byte)
	buf := (*bufp)[:0]
	buf = strconv.AppendInt(buf, l.Timestamp, 10)
	buf = append(buf, ' ')
	buf = append(buf, l.TraceID...)
	buf = append(buf, ' ')
	buf = append(buf, l.Method...)
	buf = append(buf, ' ')
	buf = append(buf, l.Path...)
	buf = append(buf, ' ')
	buf = strconv.AppendInt(buf, int64(l.Status), 10)
	buf = append(buf, ' ')
	buf = strconv.AppendInt(buf, l.LatencyUs, 10)
	buf = append(buf, "us "...)
	buf = append(buf, l.ClientIP...)
	s := string(buf) // string(buf) 会发生一次拷贝，s 与池里的 buffer 解耦，安全
	lineBufPool.Put(bufp)
	return s
}
