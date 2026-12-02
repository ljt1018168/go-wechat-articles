// Kafka 的「同一条消息被多个组独立消费 + 可回放」是 channel 做不到的
// 两个 consumer group 各自维护自己的 offset，互不干扰
type ConsumerGroup struct {
    topic   string
    groupID string
    offset  int64 // 每个 group 一份，互不影响
}

// 回放：把 offset 重置到 0，三天前的消息能再消费一遍
func (g *ConsumerGroup) ReplayFrom(start int64) {
    g.offset = start
}

// channel 里一条消息被一个 goroutine 取走就没了，
// 你既没法让第二个消费者再拿一遍，也没法把它「倒带」
