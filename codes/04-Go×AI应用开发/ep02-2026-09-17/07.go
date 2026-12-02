// ❌ 错误：把 arguments 当成已经解析好的对象
m := tc.Function.Arguments.(map[string]any) // panic: string 不能断言成 map
city := m["city"].(string)
