sc := bufio.NewScanner(resp.Body)
// 初始缓冲 64KB，单行上限 1MB（按业务上限定，别拍脑袋给个 100MB）
sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
