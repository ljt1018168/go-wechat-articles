func TestWithAssert(t *testing.T) {
	got, err := find(-1)
	assert.NoError(t, err)          // 失败，但函数继续
	assert.NotNil(t, got)
	t.Logf("got.ID = %d", got.ID)   // got 是 nil，这里会 panic
}
