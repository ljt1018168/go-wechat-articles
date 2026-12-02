func TestParseAmount_DeliberatelyWrongCase(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int64
		wantErr error
	}{
		{name: "正常", in: "1.00", want: 100},
		{name: "我故意写错的期望", in: "2.00", want: 999}, // 错的就是它
		{name: "排最后的错误用例", in: "abc", wantErr: money.ErrFormat},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := money.ParseAmount(tc.in)
			if tc.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
