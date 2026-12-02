func hasScope(have, want string) bool {
	for _, s := range strings.Fields(have) {
		if s == want {
			return true
		}
	}
	return false
}
