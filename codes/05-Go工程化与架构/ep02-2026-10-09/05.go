func TestWelcome_WithGomock(t *testing.T) {
	ctrl := gomock.NewController(t) // Go 1.14+ 起自动注册 Cleanup，不用再写 ctrl.Finish()
	users := mocks.NewMockUserGetter(ctrl)
	sender := mocks.NewMockSender(ctrl)

	u := testUsers()
	users.EXPECT().Get(gomock.Any(), int64(101)).Return(u[101], nil)
	users.EXPECT().Get(gomock.Any(), int64(202)).Return(u[202], nil).Times(2)
	users.EXPECT().Get(gomock.Any(), int64(303)).Return(u[303], nil)

	sender.EXPECT().Send(gomock.Any(), "alice@example.com", gomock.Any(), gomock.Any()).Return(nil)
	sender.EXPECT().Send(gomock.Any(), "bob@example.com", gomock.Any(), gomock.Any()).Times(2)
	sender.EXPECT().Send(gomock.Any(), "carol@example.com", gomock.Any(), gomock.Any()).Return(nil)

	svc := notify.New(users, sender)
	got, err := svc.Welcome(context.Background(), welcomeIDs)
	if err != nil {
		t.Fatalf("Welcome: %v", err)
	}
	// 这个 4 是照着实现的输出抄下来的，不是从需求推出来的
	if got != 4 {
		t.Errorf("sent = %d, want 4", got)
	}
}
