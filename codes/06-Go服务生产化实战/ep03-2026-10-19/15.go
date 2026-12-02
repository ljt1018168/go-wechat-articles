func keyFunc(t *jwt.Token) (any, error) {
	if t.Method.Alg() == "HS256" {
		return pubPEM, nil // 这行就是洞
	}
	return pub, nil
}
