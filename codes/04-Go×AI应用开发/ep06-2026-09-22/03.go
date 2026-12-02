// ---------------- Client（自动拉起 server 子进程） ----------------

func client() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	// 拉起一个 server 子进程，和 Claude Desktop / Cursor 拉起 MCP server 是同一套机制。
	cmd := exec.Command(exe, "--server")
	cmd.Env = append(os.Environ(), "MCP_MODE=server")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}

	sw := bufio.NewWriter(stdin)
	sr := bufio.NewReader(stdout)

	id := 0
	nextID := func() int { id++; return id }

	// send 发一个请求并读回对应的响应（按 id 对齐）。
	send := func(method string, params interface{}) (rpcResponse, error) {
		i := nextID()
		req := rpcRequest{JSONRPC: "2.0", ID: json.RawMessage(fmt.Sprintf("%d", i)), Method: method}
		if params != nil {
			b, _ := json.Marshal(params)
			req.Params = b
		}
		b, _ := json.Marshal(req)
		fmt.Fprintln(sw, string(b))
		sw.Flush()
		for {
			line, err := sr.ReadString('\n')
			if err != nil {
				return rpcResponse{}, err
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var r rpcResponse
			if err := json.Unmarshal([]byte(line), &r); err != nil {
				continue
			}
			return r, nil
		}
	}

	// 1) initialize
	t0 := time.Now()
	resp, err := send("initialize", map[string]interface{}{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]interface{}{},
		"clientInfo":      map[string]interface{}{"name": "go-mini-client", "version": "1.0.0"},
	})
	fmt.Printf("[1] initialize        %8.2f ms\n", float64(time.Since(t0).Microseconds())/1000.0)
	if err != nil {
		log.Fatal(err)
	}
	var initRes struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	_ = decodeResult(resp, &initRes)
	fmt.Printf("    协议版本=%s  server=%s@%s\n", initRes.ProtocolVersion, initRes.ServerInfo.Name, initRes.ServerInfo.Version)

	// 2) initialized 通知（没有 id，server 不回包，规范如此）
	t1 := time.Now()
	notif, _ := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: "notifications/initialized"})
	fmt.Fprintln(sw, string(notif))
	sw.Flush()
	fmt.Printf("[2] initialized 通知 %8.2f ms（无响应，符合规范）\n", float64(time.Since(t1).Microseconds())/1000.0)

	// 3) tools/list
	t2 := time.Now()
	resp, _ = send("tools/list", map[string]interface{}{})
	fmt.Printf("[3] tools/list       %8.2f ms\n", float64(time.Since(t2).Microseconds())/1000.0)
	var listRes struct {
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"tools"`
	}
	_ = decodeResult(resp, &listRes)
	fmt.Println("    发现工具：")
	for _, t := range listRes.Tools {
		fmt.Printf("     - %-12s %s\n", t.Name, t.Description)
	}

	// 4) tools/call rag_search
	t3 := time.Now()
	resp, _ = send("tools/call", map[string]interface{}{
		"name":      "rag_search",
		"arguments": map[string]interface{}{"query": "goroutine 泄漏 怎么排查", "top_k": 2},
	})
	fmt.Printf("[4] tools/call rag  %8.2f ms\n", float64(time.Since(t3).Microseconds())/1000.0)
	printCallResult(resp)

	// 5) tools/call add
	t4 := time.Now()
	resp, _ = send("tools/call", map[string]interface{}{
		"name":      "add",
		"arguments": map[string]interface{}{"a": 3, "b": 4},
	})
	fmt.Printf("[5] tools/call add   %8.2f ms\n", float64(time.Since(t4).Microseconds())/1000.0)
	printCallResult(resp)

	stdin.Close()
	_ = cmd.Wait()
}

func printCallResult(resp rpcResponse) {
	var callRes struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := decodeResult(resp, &callRes); err != nil {
		fmt.Println("    error:", err)
		return
	}
	for _, c := range callRes.Content {
		fmt.Println("    " + strings.ReplaceAll(c.Text, "\n", "\n    "))
	}
}

func decodeResult(r rpcResponse, v interface{}) error {
	if r.Error != nil {
		return errors.New(r.Error.Message)
	}
	b, _ := json.Marshal(r.Result)
	return json.Unmarshal(b, v)
}
