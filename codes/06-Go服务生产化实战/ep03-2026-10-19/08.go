u, ok := s.St.User(cl.UserID)
if !ok || u.Ver != cl.Ver {
	writeErr(w, 401, "stale_token", "token 版本与用户状态不一致")
	return
}
if p.role != "" && u.Role != p.role {
	writeErr(w, 403, "forbidden_role", "需要角色 "+p.role)
	return
}
