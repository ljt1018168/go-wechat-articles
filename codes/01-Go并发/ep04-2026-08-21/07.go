// 用 default 做"快速失败"，而不是靠 case 上下位置
select {
case v := <-chanA:
	use(v)
default:
	select {
	case v := <-chanB:
		use(v)
	case <-ctx.Done():
		return
	}
}
