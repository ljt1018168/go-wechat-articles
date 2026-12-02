var raw int64 = 30
fmt.Println(time.Duration(raw) * time.Second) // 30s   ← 想要的
fmt.Println(time.Duration(raw))               // 30ns  ← 手滑写成的
