func writeLineDirect(b *strings.Builder, l AccessLog) {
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
	b.Write(buf) // 直接写进目标 buffer，省掉一次 string 拷贝
	lineBufPool.Put(bufp)
}
