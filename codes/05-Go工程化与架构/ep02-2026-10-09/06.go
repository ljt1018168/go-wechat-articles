// fakeUsers 是手写的测试替身。没有代码生成，没有 EXPECT。
type fakeUsers struct {
	m map[int64]*store.User
}

func (f *fakeUsers) Get(_ context.Context, id int64) (*store.User, error) {
	u, ok := f.m[id]
	if !ok {
		return nil, fmt.Errorf("user %d: %w", id, store.ErrNotFound)
	}
	return u, nil
}

type fakeSender struct {
	sent []mail.Message
	err  error
}

func (f *fakeSender) Send(_ context.Context, to, subject, body string) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, mail.Message{To: to, Subject: subject, Body: body})
	return nil
}

func TestWelcome_WithFake(t *testing.T) {
	users := &fakeUsers{m: testUsers()}
	sender := &fakeSender{}
	svc := notify.New(users, sender)

	n, err := svc.Welcome(context.Background(), welcomeIDs)
	if err != nil {
		t.Fatalf("Welcome: %v", err)
	}

	// 只断言业务结果：每个用户恰好收到一封欢迎邮件。
	// 不关心 Get 调了几次、Send 调了几次、顺序如何。
	byTo := map[string]int{}
	for _, m := range sender.sent {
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
			"    期望收件人分布: %v", len(sender.sent), n, byTo, want)
	}
}
