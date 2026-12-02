func TestParseAmount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    int64
		wantErr error
	}{
		{name: "整数元", in: "12", want: 1200},
		{name: "两位小数", in: "12.34", want: 1234},
		{name: "一位小数自动补零", in: "1.5", want: 150},
		{name: "零", in: "0", want: 0},
		{name: "零角零分", in: "0.00", want: 0},
		{name: "首尾空格", in: "  9.99 ", want: 999},
		{name: "恰好到达上限", in: "1000000000.00", want: money.MaxCents},

		{name: "空字符串", in: "", wantErr: money.ErrEmpty},
		{name: "只有空格", in: "   ", wantErr: money.ErrEmpty},
		{name: "负数", in: "-1", wantErr: money.ErrNegative},
		{name: "没有整数部分", in: ".5", wantErr: money.ErrFormat},
		{name: "没有小数部分", in: "12.", wantErr: money.ErrFormat},
		{name: "小数位超过两位", in: "1.234", wantErr: money.ErrFormat},
		{name: "带千分位", in: "1,234", wantErr: money.ErrFormat},
		{name: "带货币符号", in: "¥12", wantErr: money.ErrFormat},
		{name: "科学计数法", in: "1e3", wantErr: money.ErrFormat},
		{name: "超过上限", in: "1000000000.01", wantErr: money.ErrTooLarge},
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

			require.NoError(t, err) // 失败就别往下走了，err 非 nil 时 got 没意义
			assert.Equal(t, tc.want, got)

			back, err := money.ParseAmount(money.FormatCents(tc.want))
			require.NoError(t, err)
			assert.Equal(t, tc.want, back, "FormatCents / ParseAmount 往返应当无损")
		})
	}
}
