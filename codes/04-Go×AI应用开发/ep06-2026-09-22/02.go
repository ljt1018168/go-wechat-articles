// main.go
// Go 1.23
// 一个最小但真实的 MCP Server + Client，零依赖（只用标准库）。
// 运行方式：
//   1) 启动 server 模式（被 client 拉起，或手动跑）：
//        MCP_MODE=server go run main.go
//   2) 启动 client（会自动拉起一个 server 子进程，跑完整握手）：
//        go run main.go --client
//
// 它演示了 MCP 的真相：stdio 上、一行一个 JSON-RPC 2.0 消息。
// server 暴露两个工具：rag_search（把 ep04 的向量检索接进来）+ add（演示 number 参数）。

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// ---------------- JSON-RPC 2.0 信封 ----------------

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

type rpcError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// writeRPC 把响应写成"一行一个 JSON + 换行"。这是 MCP stdio 的帧格式。
func writeRPC(w *bufio.Writer, r rpcResponse) {
	b, _ := json.Marshal(r)
	fmt.Fprintln(w, string(b))
	w.Flush()
}

// ---------------- Server ----------------

const (
	serverName    = "go-mini-mcp"
	serverVersion = "1.0.0"
)

// 支持的协议版本（新→旧）。client 在 initialize 里带上它支持的最新版，
// 我们若在列表里就回显，否则回退到我们能接受的最低兼容版本。
var supportedProtocols = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

func negotiateProtocol(clientVer string) string {
	for _, v := range supportedProtocols {
		if v == clientVer {
			return v
		}
	}
	return supportedProtocols[len(supportedProtocols)-1]
}

func toolList() map[string]interface{} {
	return map[string]interface{}{
		"tools": []map[string]interface{}{
			{
				"name":        "rag_search",
				"description": "在本地知识库里做 TF-IDF 向量检索，返回最相关的片段（演示把 RAG 接进 MCP）",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]interface{}{"type": "string", "description": "查询文本"},
						"top_k": map[string]interface{}{"type": "integer", "description": "返回几条，默认 1"},
					},
					"required": []string{"query"},
				},
			},
			{
				"name":        "add",
				"description": "两个数相加，演示带 number 类型参数的工具",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"a": map[string]interface{}{"type": "number"},
						"b": map[string]interface{}{"type": "number"},
					},
					"required": []string{"a", "b"},
				},
			},
		},
	}
}

func callTool(name string, args map[string]interface{}) (string, bool) {
	switch name {
	case "rag_search":
		q, _ := args["query"].(string)
		topK := 1
		if v, ok := args["top_k"].(float64); ok && int(v) > 0 {
			topK = int(v)
		}
		hits := search(q, topK)
		var sb strings.Builder
		for i, h := range hits {
			fmt.Fprintf(&sb, "[%d] (score=%.4f) %s\n", i+1, h.score, h.text)
		}
		return strings.TrimSpace(sb.String()), false
	case "add":
		a, _ := args["a"].(float64)
		b, _ := args["b"].(float64)
		return fmt.Sprintf("%.0f + %.0f = %.0f", a, b, a+b), false
	default:
		return "unknown tool: " + name, true
	}
}

func serve() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	log.SetOutput(os.Stderr) // 关键：日志只走 stderr，绝不可写 stdout（否则协议被污染）

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Println("read error:", err)
			}
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeRPC(writer, rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32700, Message: "Parse error"},
			})
			continue
		}

		isNotification := len(req.ID) == 0 // 通知没有 id，不回包

		switch req.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(req.Params, &p)
			writeRPC(writer, rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]interface{}{
					"protocolVersion": negotiateProtocol(p.ProtocolVersion),
					"capabilities":    map[string]interface{}{"tools": map[string]interface{}{"listChanged": true}},
					"serverInfo":      map[string]interface{}{"name": serverName, "version": serverVersion},
				},
			})
		case "ping":
			writeRPC(writer, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{}})
		case "tools/list":
			writeRPC(writer, rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: toolList()})
		case "tools/call":
			var p struct {
				Name      string                 `json:"name"`
				Arguments map[string]interface{} `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &p)
			if p.Arguments == nil {
				p.Arguments = map[string]interface{}{}
			}
			text, isErr := callTool(p.Name, p.Arguments)
			writeRPC(writer, rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]interface{}{
					"content": []map[string]interface{}{
						{"type": "text", "text": text},
					},
					"isError": isErr,
				},
			})
		default:
			if isNotification {
				log.Println("ignored notification:", req.Method)
				continue
			}
			writeRPC(writer, rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32601, Message: "Method not found: " + req.Method},
			})
		}
	}
}
