wantErr error // nil 表示期望成功

...

if tc.wantErr != nil {
	require.Error(t, err)
	assert.ErrorIs(t, err, tc.wantErr) // 关键：不只是"出错了"，而是"出的是我以为的那个错"
	return
}
