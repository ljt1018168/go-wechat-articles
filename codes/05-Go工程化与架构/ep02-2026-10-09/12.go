// 不用任何替身：真实的 store.UserStore（内存后端）+ 真实的 mail.MemSender
func TestWelcome_WithRealImplementations(t *testing.T) {
	st := store.NewUserStore(
		store.User{ID: 101, Name: "Alice", Email: "alice@example.com"},
		store.User{ID: 202, Name: "Bob", Email: "bob@example.com"},
		store.User{ID: 303, Name: "Carol", Email: "carol@example.com"},
	)
	sender := mail.NewMemSender()
	svc := notify.New(st, sender)

	n, err := svc.Welcome(context.Background(), welcomeIDs)
	if err != nil {
		t.Fatalf("Welcome: %v", err)
	}

	byTo := map[string]int{}
	for _, m := range sender.Sent() {
		byTo[m.To]++
	}
	want := map[string]int{
		"alice@example.com": 1,
		"bob@example.com":   1,
		"carol@example.com": 1,
	}
	if !reflect.DeepEqual(byTo, want) {
		t.Fatalf("每个用户应该恰好收到一封欢迎邮件\n"+
			"    实际发出 %d 封（Welcome 返回 %d）\n"+
			"    实际收件人分布: %v\n"+
			"    期望收件人分布: %v", len(sender.Sent()), n, byTo, want)
	}
	// 顺手断言一下底层查询次数——这是真实实现才有的能力
	if got := st.Queries(); got != 3 {
		t.Fatalf("底层查询次数 = %d, want 3", got)
	}
}
