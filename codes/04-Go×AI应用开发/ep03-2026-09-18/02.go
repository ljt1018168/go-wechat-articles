// Go 最小 Agent 循环 demo（Go 1.23，go run 即可，无需 API key）
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

// ===== 数据结构（对齐 OpenAI Chat Completions 协议）=====

type Message struct {
	Role       string    `json:"role"` // system / user / assistant / tool
	Content    string    `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string    `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"` // "function"
	Function FunctionCall   `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // 注意：是 JSON 字符串，不是对象
}

// Tool 是「模型能调用一个工具」的本地实现。
type Tool struct {
	Name        string
	Description string
	Fn          func(ctx context.Context, args string) (string, error)
}

// ===== LLM 客户端（这里连的是本地 mock）=====

type LLMClient struct {
	baseURL string
	model   string
	http    *http.Client
}

func (c *LLMClient) chat(ctx context.Context, messages []Message, tools []Tool) (*Message, string, error) {
	// 把 tools 压成 toolSpec 列表，拼出请求体，POST 到 /v1/chat/completions
	reqBody := map[string]any{"model": c.model, "messages": messages}
	toolsSpec := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		toolsSpec = append(toolsSpec, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": t.Name, "description": t.Description,
			},
		})
	}
	if len(toolsSpec) > 0 {
		reqBody["tools"] = toolsSpec
	}
	payload, _ := json.Marshal(reqBody)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/chat/completions", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out struct {
		Choices []struct {
			Message      Message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, "", err
	}
	if len(out.Choices) == 0 {
		return nil, "", fmt.Errorf("empty choices")
	}
	ch := out.Choices[0]
	return &ch.Message, ch.FinishReason, nil
}

// ===== Agent：核心就是一个 while 循环 =====

type Agent struct {
	client  *LLMClient
	tools   map[string]Tool
	maxIter int
	trace   bool
}

func NewAgent(client *LLMClient, tools []Tool, maxIter int) *Agent {
	m := make(map[string]Tool, len(tools))
	for _, t := range tools {
		m[t.Name] = t
	}
	if maxIter <= 0 {
		maxIter = 10
	}
	return &Agent{client: client, tools: m, maxIter: maxIter}
}

func (a *Agent) Run(ctx context.Context, userPrompt string) (string, error) {
	messages := []Message{{Role: "user", Content: userPrompt}}

	for turn := 0; turn < a.maxIter; turn++ {
		assistant, reason, err := a.client.chat(ctx, messages, a.toolsList())
		if err != nil {
			return "", fmt.Errorf("turn %d: %w", turn, err)
		}
		messages = append(messages, *assistant) // 关键：原样加回

		if a.trace {
			fmt.Printf("[turn %d] finish_reason=%s\n", turn, reason)
		}

		switch reason {
		case "stop":
			return assistant.Content, nil
		case "tool_calls":
			for _, tc := range assistant.ToolCalls {
				result := a.execute(ctx, tc)
				if a.trace {
					fmt.Printf("   ← tool[%s]: %s\n", tc.ID, result)
				}
				messages = append(messages, Message{
					Role:       "tool",
					ToolCallID: tc.ID, // 必须带回，模型才能对齐
					Content:    result,
				})
			}
			// 不 return，继续下一轮
		default:
			return assistant.Content, nil
		}
	}
	return "", fmt.Errorf("超过最大轮次 %d，强制终止（防死循环）", a.maxIter)
}

func (a *Agent) execute(ctx context.Context, tc ToolCall) string {
	tool, ok := a.tools[tc.Function.Name]
	if !ok {
		return fmt.Sprintf("error: 未知工具 %q", tc.Function.Name)
	}
	res, err := tool.Fn(ctx, tc.Function.Arguments)
	if err != nil {
		return fmt.Sprintf("error: %v", err) // 生产上不 panic，把错误回传模型
	}
	return res
}

func (a *Agent) toolsList() []Tool {
	out := make([]Tool, 0, len(a.tools))
	for _, t := range a.tools {
		out = append(out, t)
	}
	return out
}

// ===== 本地 mock：首轮并行调两个工具，次轮 stop =====

func mockHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req struct {
		Messages []Message `json:"messages"`
	}
	_ = json.Unmarshal(body, &req)
	w.Header().Set("Content-Type", "application/json")
	last := req.Messages[len(req.Messages)-1]

	if last.Role == "user" {
		// 首轮：让模型决定并行调两个工具
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"finish_reason": "tool_calls",
				"message": map[string]any{
					"role": "assistant",
					"tool_calls": []map[string]any{
						{"id": "call_paris", "type": "function",
							"function": map[string]any{"name": "getWeather", "arguments": `{"city":"Paris"}`}},
						{"id": "call_tokyo", "type": "function",
							"function": map[string]any{"name": "getWeather", "arguments": `{"city":"Tokyo"}`}},
					},
				},
			}},
		})
		return
	}
	// 次轮：工具结果已回传，给出最终答复
	json.NewEncoder(w).Encode(map[string]any{
		"choices": []map[string]any{{
			"finish_reason": "stop",
			"message": map[string]any{
				"role":    "assistant",
				"content": "巴黎 18°C 多云；东京 22°C 晴。东京比巴黎暖约 4°C。",
			},
		}},
	})
}

func getWeatherTool() Tool {
	return Tool{
		Name:        "getWeather",
		Description: "查询指定城市的当前天气",
		Fn: func(ctx context.Context, args string) (string, error) {
			var p struct {
				City string `json:"city"`
			}
			if err := json.Unmarshal([]byte(args), &p); err != nil {
				return "", err
			}
			switch strings.ToLower(p.City) {
			case "paris":
				return "Paris: 18°C, 多云", nil
			case "tokyo":
				return "Tokyo: 22°C, 晴", nil
			default:
				return fmt.Sprintf("%s: 数据暂缺", p.City), nil
			}
		},
	}
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(mockHandler))
	defer srv.Close()

	client := &LLMClient{baseURL: srv.URL, model: "mock",
		http: &http.Client{Timeout: 5 * time.Second}}
	agent := NewAgent(client, []Tool{getWeatherTool()}, 10)
	agent.trace = true

	answer, err := agent.Run(context.Background(), "巴黎和东京天气对比一下")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("最终答复:", answer)
}
