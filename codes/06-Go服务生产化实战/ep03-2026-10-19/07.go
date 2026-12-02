if hr := r.Header.Get("X-Role"); hr != "" {
	cl.Role = hr
}
