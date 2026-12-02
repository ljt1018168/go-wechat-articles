package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

// Canary 判断这个租户的请求要不要进灰度版本。
// 关键点：桶数固定 1000，调比例只动 permille，已进灰度的租户不会被踢出来。
func Canary(tenantID string, permille int) bool {
	sum := sha256.Sum256([]byte(tenantID))
	return int(binary.BigEndian.Uint64(sum[:8])%1000) < permille
}

func main() {
	fmt.Printf("%-14s %6s %6s %6s\n", "租户", "5%", "10%", "20%")
	for _, t := range []string{"tenant-0001", "tenant-0002", "tenant-0003", "tenant-0004",
		"tenant-0005", "tenant-0006", "tenant-0007", "tenant-0008"} {
		fmt.Printf("%-14s %6v %6v %6v\n", t, Canary(t, 50), Canary(t, 100), Canary(t, 200))
	}

	first := Canary("tenant-0001", 100)
	for i := 0; i < 10; i++ {
		if Canary("tenant-0001", 100) != first {
			fmt.Println("不稳定！")
			return
		}
	}
	fmt.Println("同一租户连续问 10 次，答案一致")
}
