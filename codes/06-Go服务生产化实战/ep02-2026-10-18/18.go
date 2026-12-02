dec := json.NewDecoder(bytes.NewReader(data))
dec.DisallowUnknownFields() // 配置写错要立刻炸，不能静默失效
if err := dec.Decode(&raw); err != nil {
	return fmt.Errorf("解析 %s: %w", path, err)
}
