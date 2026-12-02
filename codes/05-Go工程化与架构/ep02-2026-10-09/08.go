func (s *Service) Welcome(ctx context.Context, ids []int64) (int, error) {
	seen := make(map[int64]struct{}, len(ids))
	sent := 0
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue // 上游事件流里同一个 id 可能出现多次，一个用户只发一封
		}
		seen[id] = struct{}{}

		u, err := s.users.Get(ctx, id)
		// 下面完全不变
		...
	}
	return sent, nil
}
