c.log.Info("ok", "trace_id", traceID, "attempt", attempt+1,
	"prompt_tokens", cr.Usage.PromptTokens,
	"completion_tokens", cr.Usage.CompletionTokens,
	"latency_ms", time.Since(start).Milliseconds())
