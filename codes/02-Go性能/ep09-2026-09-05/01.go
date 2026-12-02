package main

import "fmt"

type AccessLog struct {
	Timestamp int64
	TraceID   string
	Method    string
	Path      string
	Status    int
	LatencyUs int64
	ClientIP  string
}

// 朴素版：直接用 fmt.Sprintf 拼一行日志
func renderLineNaive(l AccessLog) string {
	return fmt.Sprintf("%d %s %s %s %d %dus %s",
		l.Timestamp, l.TraceID, l.Method, l.Path, l.Status, l.LatencyUs, l.ClientIP)
}
