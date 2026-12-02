func TestRequireInGoroutine(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		require.NoError(t, errors.New("boom from goroutine"))
		t.Log("这行不会执行")
	}()
	wg.Wait()
	t.Log("但父测试继续执行了，而且它自己不知道已失败")
}
