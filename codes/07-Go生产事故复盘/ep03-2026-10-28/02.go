//go:noinline
func grow(n int) byte {
	var pad [4096]byte
	pad[n%len(pad)] = byte(n)
	if n > 0 {
		pad[1] += grow(n - 1) // pad 跨调用存活，但不逃逸
	}
	return pad[n%len(pad)]
}
