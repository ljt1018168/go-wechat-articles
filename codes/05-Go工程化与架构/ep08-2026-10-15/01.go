// internal/lab/retry.go（节选）：一次重试需要的全部东西
type Policy struct {
	MaxAttempts int           // 总尝试次数上限，含首次
	Base        time.Duration // 基础退避
	Max         time.Duration // 退避上限
	Jitter      Jitter        // 抖动策略：none / full / equal / decorrelated
	Retryable   Retryable     // 什么错误值得重试 —— 最容易被忽略的一个字段
	Budget      *Budget       // 重试预算，nil 表示不设
	Sleep       SleepFunc     // 抽出来是为了测试能换掉时钟
	Rand        *rand.Rand
}
