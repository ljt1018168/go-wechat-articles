c := &authz.Claims{}
_, _, _ = jwt.NewParser().ParseUnverified(raw, c)
// c.UserID == "bob"
