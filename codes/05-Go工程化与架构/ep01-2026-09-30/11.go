tests := []struct {
	name    string
	in      string
	wantErr bool // 只关心"报没报错"
}{
	{name: "空字符串", in: "", wantErr: true},
	{name: "负数", in: "-1", wantErr: true},
}
