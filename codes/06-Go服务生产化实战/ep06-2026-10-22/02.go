// 接收端：验签 + 新鲜度检查。body 必须是「收到的那串字节」
func verify(secret string, r *http.Request) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1MB 上限
	if err != nil {
		return nil, err
	}
	tsStr := r.Header.Get("X-Webhook-Timestamp")
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return nil, errors.New("missing timestamp")
	}
	if d := time.Since(time.Unix(ts, 0)); d > 5*time.Minute || d < -5*time.Minute {
		return nil, errors.New("stale delivery")
	}
	m := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(m, "%d.", ts) // 时间戳也进签名，改时间戳就废掉签名
	m.Write(raw)
	want := "v1=" + hex.EncodeToString(m.Sum(nil))
	if !hmac.Equal([]byte(want), []byte(r.Header.Get("X-Webhook-Signature"))) {
		return nil, errors.New("bad signature")
	}
	return raw, nil // 交给后面的业务逻辑，它要解析就解析这份
}
