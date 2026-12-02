if len(t.C) > 0 { // 老写法：判断有没有积压的 tick
	<-t.C
	doWork()
}
