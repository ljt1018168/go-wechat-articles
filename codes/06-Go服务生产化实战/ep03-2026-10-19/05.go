tid := r.URL.Query().Get("tenant")
if tid == "" {
	tid = cl.TenantID
}
