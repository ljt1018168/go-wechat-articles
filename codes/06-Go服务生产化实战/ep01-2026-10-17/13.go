func (s *Server) tenantMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := tenant.Parse(r.Header.Get("X-Tenant-ID"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing_or_invalid_tenant", err)
			return
		}
		next.ServeHTTP(w, r.WithContext(tenant.WithID(r.Context(), id)))
	})
}

// 全项目读租户的地方，只有这一个函数。
func (s *Server) scope(r *http.Request) (store.Scope, error) {
	id, err := tenant.FromContext(r.Context())
	if err != nil {
		return store.Scope{}, err
	}
	return store.ForTenant(id)
}
