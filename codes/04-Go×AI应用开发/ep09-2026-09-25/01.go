package main

import (
	"context"
	"encoding/json"
	"fmt"
)

type agent struct {
	client  *llmClient
	maxIter int
	callLLM func(ctx context.Context, msgs []chatMessage) (string, []toolCall, string, error)
}

// run 是最小的 Agent 循环（ep03 同款）：
// 不断把消息发给 LLM，如果模型要求调用工具，就本地 dispatch 执行、把结果塞回消息，
// 直到模型直接给出最终答案（finish_reason=stop）。
func (a *agent) run(ctx context.Context, userQ string) (string, error) {
	msgs := []chatMessage{{Role: "user", Content: userQ}}
	for i := 0; i < a.maxIter; i++ {
		fmt.Printf("\n=== turn %d ===\n", i+1)
		content, calls, _, err := a.callLLM(ctx, msgs)
		if err != nil {
			return "", err
		}
		if len(calls) == 0 {
			return content, nil
		}
		// 把带 tool_calls 的 assistant 消息原样回塞（这是 ep02/03 反复强调的坑）
		msgs = append(msgs, chatMessage{Role: "assistant", Content: content, ToolCalls: calls})
		for _, tc := range calls {
			fmt.Printf("  -> 模型请求工具: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)
			t, ok := tools[tc.Function.Name]
			if !ok {
				msgs = append(msgs, chatMessage{Role: "tool", ToolCallID: tc.ID, Content: fmt.Sprintf("未知工具: %s", tc.Function.Name)})
				continue
			}
			res, rerr := t.run(json.RawMessage(tc.Function.Arguments))
			if rerr != nil {
				res = fmt.Sprintf("工具执行出错: %v", rerr)
			}
			fmt.Printf("  <- 工具返回: %s\n", res)
			msgs = append(msgs, chatMessage{Role: "tool", ToolCallID: tc.ID, Name: tc.Function.Name, Content: res})
		}
	}
	return "", fmt.Errorf("超过最大迭代次数 %d", a.maxIter)
}
