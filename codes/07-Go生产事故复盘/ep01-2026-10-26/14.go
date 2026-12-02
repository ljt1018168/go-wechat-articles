select {
default:
case <-t.C:
	doWork()
}
