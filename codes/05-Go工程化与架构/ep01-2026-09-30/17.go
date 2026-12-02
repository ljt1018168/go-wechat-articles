func TestWithRequire(t *testing.T) {
	got, err := find(-1)
	require.NoError(t, err)         // 失败 → FailNow → 停下来
	require.NotNil(t, got)
	t.Logf("got.ID = %d", got.ID)   // 永远不会执行
}
