func TestAllRoutesRejectAnonymous(t *testing.T) {
	s := app.New(app.Guarded)
	for _, rt := range s.Routes() {
		method, path, _ := strings.Cut(rt, " ")
		path = strings.ReplaceAll(path, "{id}", "ord-01")
		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rt == "POST /api/login" {
			continue
		}
		if rec.Code < 400 {
			t.Errorf("%-32s 匿名访问返回 %d", rt, rec.Code)
		}
	}
}
